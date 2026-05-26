package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

type Task struct {
	Path  string
	Empty bool
}

type Hunk struct {
	Name   string
	Commit string
	Lines  int
}

func ListFiles(repo, rev string) ([]string, error) {
	cmd := exec.Command("git", "ls-tree", "-r", "--name-only", "-z", rev)
	cmd.Dir = repo
	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("git ls-tree failed: %w: %s", err, strings.TrimSpace(string(out)))
	}
	parts := bytes.Split(out, []byte{0})
	files := make([]string, 0, len(parts))
	for _, p := range parts {
		if len(p) == 0 {
			continue
		}
		files = append(files, string(p))
	}
	return files, nil
}

func IsEmptyFile(repo, rev, path string) (bool, error) {
	cmd := exec.Command("git", "cat-file", "-s", rev+":"+path)
	cmd.Dir = repo
	out, err := cmd.CombinedOutput()
	if err != nil {
		return false, fmt.Errorf("git cat-file failed: %w: %s", err, strings.TrimSpace(string(out)))
	}
	sizeStr := strings.TrimSpace(string(out))
	size, err := strconv.ParseInt(sizeStr, 10, 64)
	if err != nil {
		return false, err
	}
	return size == 0, nil
}

func BlameFile(repo, rev, path string, useCommitter bool) ([]Hunk, error) {
	cmd := exec.Command("git", "blame", "--porcelain", rev, "--", path)
	cmd.Dir = repo
	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("git blame failed: %w: %s", err, strings.TrimSpace(string(out)))
	}
	parser := newBlameParser(repo, useCommitter, out)
	var result []Hunk
	for {
		h, err := parser.next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		result = append(result, *h)
	}
	return result, nil
}

type blameParser struct {
	scanner      *bufio.Scanner
	repo         string
	useCommitter bool
	headRe       *regexp.Regexp
	cache        map[string]*names
}

type names struct {
	author    string
	committer string
}

func newBlameParser(repo string, useCommitter bool, data []byte) *blameParser {
	scanner := bufio.NewScanner(bytes.NewReader(data))
	scanner.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)
	return &blameParser{
		scanner:      scanner,
		repo:         repo,
		useCommitter: useCommitter,
		headRe:       regexp.MustCompile(`^[0-9a-f]{7,40}\b`),
		cache:        make(map[string]*names),
	}
}

func (p *blameParser) next() (*Hunk, error) {
	for p.scanner.Scan() {
		header := strings.TrimSpace(p.scanner.Text())
		if header == "" {
			continue
		}
		sha, lines, ok := parseHeader(header, p.headRe)
		if !ok {
			continue
		}
		entry := p.entryForCommit(sha)
		author, committer, err := p.readMetadata(entry)
		if err != nil {
			return nil, err
		}
		if err := p.skipContent(lines - 1); err != nil {
			return nil, err
		}
		name, err := p.resolveName(entry, author, committer, sha)
		if err != nil {
			return nil, err
		}
		return &Hunk{Name: name, Commit: sha, Lines: lines}, nil
	}
	if err := p.scanner.Err(); err != nil {
		return nil, err
	}
	return nil, io.EOF
}

func parseHeader(line string, re *regexp.Regexp) (string, int, bool) {
	if !re.MatchString(line) {
		return "", 0, false
	}
	fields := strings.Fields(line)
	if len(fields) == 0 {
		return "", 0, false
	}
	sha := strings.TrimPrefix(fields[0], "^")
	lines := 1
	if len(fields) >= 4 {
		if v, err := strconv.Atoi(fields[3]); err == nil && v > 0 {
			lines = v
		}
	}
	return sha, lines, true
}

func (p *blameParser) entryForCommit(sha string) *names {
	entry, ok := p.cache[sha]
	if !ok {
		entry = &names{}
		p.cache[sha] = entry
	}
	return entry
}

func (p *blameParser) readMetadata(entry *names) (string, string, error) {
	var author, committer string
	for p.scanner.Scan() {
		line := p.scanner.Text()
		if strings.HasPrefix(line, "\t") {
			return author, committer, nil
		}
		if strings.HasPrefix(line, "author ") {
			author = strings.TrimSpace(strings.TrimPrefix(line, "author "))
			entry.author = author
			continue
		}
		if strings.HasPrefix(line, "committer ") {
			committer = strings.TrimSpace(strings.TrimPrefix(line, "committer "))
			entry.committer = committer
			continue
		}
	}
	if err := p.scanner.Err(); err != nil {
		return "", "", err
	}
	return "", "", io.ErrUnexpectedEOF
}

func (p *blameParser) skipContent(remaining int) error {
	for i := 0; i < remaining; i++ {
		if err := p.skipSingleLine(); err != nil {
			return err
		}
	}
	return nil
}

func (p *blameParser) skipSingleLine() error {
	if !p.scanner.Scan() {
		if err := p.scanner.Err(); err != nil {
			return err
		}
		return io.ErrUnexpectedEOF
	}
	line := p.scanner.Text()
	if strings.HasPrefix(line, "\t") {
		return nil
	}
	for {
		if strings.HasPrefix(line, "author ") {
			if v := strings.TrimSpace(strings.TrimPrefix(line, "author ")); v != "" {
				p.cacheUpdateAuthor(v)
			}
		} else if strings.HasPrefix(line, "committer ") {
			if v := strings.TrimSpace(strings.TrimPrefix(line, "committer ")); v != "" {
				p.cacheUpdateCommitter(v)
			}
		}
		if !p.scanner.Scan() {
			if err := p.scanner.Err(); err != nil {
				return err
			}
			return io.ErrUnexpectedEOF
		}
		line = p.scanner.Text()
		if strings.HasPrefix(line, "\t") {
			return nil
		}
	}
}

func (p *blameParser) resolveName(entry *names, author, committer, sha string) (string, error) {
	name := strings.TrimSpace(author)
	if p.useCommitter {
		candidate := strings.TrimSpace(committer)
		if candidate == "" {
			candidate = strings.TrimSpace(entry.committer)
		}
		name = candidate
	} else if name == "" {
		name = strings.TrimSpace(entry.author)
	}
	if name != "" {
		return name, nil
	}
	resolved, err := nameForCommit(p.repo, sha, p.useCommitter)
	if err != nil {
		return "", err
	}
	resolved = strings.TrimSpace(resolved)
	if p.useCommitter {
		entry.committer = resolved
	} else {
		entry.author = resolved
	}
	return resolved, nil
}

func (p *blameParser) cacheUpdateAuthor(name string) {
	if name == "" {
		return
	}
	for _, entry := range p.cache {
		if entry.author == "" {
			entry.author = name
		}
	}
}

func (p *blameParser) cacheUpdateCommitter(name string) {
	if name == "" {
		return
	}
	for _, entry := range p.cache {
		if entry.committer == "" {
			entry.committer = name
		}
	}
}

func LastCommitForFile(repo, rev, path string, useCommitter bool) (string, string, error) {
	format := "%H%x00%an"
	if useCommitter {
		format = "%H%x00%cn"
	}
	cmd := exec.Command("git", "log", "-n", "1", "--pretty=format:"+format, rev, "--", path)
	cmd.Dir = repo
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", "", fmt.Errorf("git log failed: %w: %s", err, strings.TrimSpace(string(out)))
	}
	parts := strings.Split(string(out), "\x00")
	if len(parts) < 2 {
		return "", "", errors.New("unexpected log output")
	}
	sha := strings.TrimSpace(parts[0])
	name := strings.TrimSpace(parts[1])
	if name == "" {
		n, err := nameForCommit(repo, sha, useCommitter)
		if err != nil {
			return "", "", err
		}
		name = n
	}
	return name, sha, nil
}

func nameForCommit(repo, commit string, useCommitter bool) (string, error) {
	format := "%an"
	if useCommitter {
		format = "%cn"
	}
	cmd := exec.Command("git", "show", "-s", "--pretty=format:"+format, commit)
	cmd.Dir = repo
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("git show failed: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return strings.TrimSpace(string(out)), nil
}
