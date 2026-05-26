package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"text/tabwriter"

	"github.com/spf13/pflag"
)

type outputFormat string

const (
	formatTabular   outputFormat = "tabular"
	formatCSV       outputFormat = "csv"
	formatJSON      outputFormat = "json"
	formatJSONLines outputFormat = "json-lines"
)

type config struct {
	repository   string
	revision     string
	orderBy      string
	useCommitter bool
	extensions   []string
	languages    []string
	exclude      []string
	restrict     []string
	workers      int
	progress     bool
	format       outputFormat
}

const (
	orderLines   = "lines"
	orderCommits = "commits"
	orderFiles   = "files"
)

func main() {
	cfg, err := parseFlags()
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	stats, hadErr, err := run(cfg)
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if len(stats) == 0 {
		printOutput(nil, cfg)
	} else {
		order := Make(cfg.orderBy)
		sort.Slice(stats, func(i, j int) bool { return order(stats[i], stats[j]) })
		printOutput(stats, cfg)
	}
	if hadErr {
		os.Exit(1)
	}
}

func parseFlags() (config, error) {
	var cfg config
	pflag.StringVar(&cfg.repository, "repository", ".", "path to git repository")
	pflag.StringVar(&cfg.revision, "revision", "HEAD", "revision to analyze")
	pflag.StringVar(&cfg.orderBy, "order-by", orderLines, "sort key: lines|commits|files")
	pflag.BoolVar(&cfg.useCommitter, "use-committer", false, "use committer instead of author")
	pflag.StringSliceVar(&cfg.extensions, "extensions", nil, "filter by file extensions, comma-separated")
	pflag.StringSliceVar(&cfg.languages, "languages", nil, "filter by languages, comma-separated")
	pflag.StringSliceVar(&cfg.exclude, "exclude", nil, "exclude glob patterns")
	pflag.StringSliceVar(&cfg.restrict, "restrict-to", nil, "include-only glob patterns")
	pflag.IntVar(&cfg.workers, "workers", 8, "number of parallel workers")
	pflag.BoolVar(&cfg.progress, "progress", false, "print progress to stderr")
	pflag.StringVar((*string)(&cfg.format), "format", string(formatTabular), "output format: tabular|csv|json|json-lines")
	pflag.Parse()

	cfg.orderBy = strings.ToLower(cfg.orderBy)
	switch cfg.orderBy {
	case orderLines, orderCommits, orderFiles:
	default:
		return cfg, fmt.Errorf("invalid --order-by value")
	}
	switch cfg.format {
	case formatTabular, formatCSV, formatJSON, formatJSONLines:
	default:
		return cfg, fmt.Errorf("invalid --format value")
	}
	return cfg, nil
}

func run(cfg config) ([]Stat, bool, error) {
	extSet, langExtSet, unknownLangs, err := prepareLanguageFilters(cfg)
	if err != nil {
		return nil, false, err
	}
	for _, lang := range unknownLangs {
		_, _ = fmt.Fprintf(os.Stderr, "warning: unknown language '%s'\n", lang)
	}

	matcher := NewMatcher(extSet, langExtSet, cfg.exclude, cfg.restrict)
	files, err := ListFiles(cfg.repository, cfg.revision)
	if err != nil {
		return nil, false, fmt.Errorf("file listing failed: %w", err)
	}
	selected := filterFiles(files, matcher)
	if len(selected) == 0 {
		return nil, false, nil
	}
	stats, hadErr := collectStats(cfg, selected)
	return stats, hadErr, nil
}

func prepareLanguageFilters(cfg config) (map[string]struct{}, map[string]struct{}, []string, error) {
	languageMap, err := LanguageMap()
	if err != nil {
		return nil, nil, nil, fmt.Errorf("language mapping load failed: %w", err)
	}
	extSet := normalizeExtensions(cfg.extensions)
	langExtSet, unknownLangs := extensionsForLanguages(cfg.languages, languageMap)
	return extSet, langExtSet, unknownLangs, nil
}

func filterFiles(files []string, matcher Matcher) []string {
	var selected []string
	for _, f := range files {
		if matcher.Match(f) {
			selected = append(selected, f)
		}
	}
	return selected
	}

func collectStats(cfg config, selected []string) ([]Stat, bool) {
	aggregator := New()
	tasks := make(chan Task, len(selected))
	var wg sync.WaitGroup
	var processed int64
	var hadErr int32
	workers := cfg.workers
	if workers < 1 {
		workers = 1
	}

	startWorker := func() {
			defer wg.Done()
			for task := range tasks {
				if task.Empty {
					name, commit, err := LastCommitForFile(cfg.repository, cfg.revision, task.Path, cfg.useCommitter)
					if err != nil {
						_, _ = fmt.Fprintf(os.Stderr, "log failed for %s: %v\n", task.Path, err)
						atomic.StoreInt32(&hadErr, 1)
						reportProgress(cfg.progress, &processed, len(selected))
						continue
					}
					aggregator.Add(name, commit, task.Path, 0)
					reportProgress(cfg.progress, &processed, len(selected))
					continue
				}

				hunks, err := BlameFile(cfg.repository, cfg.revision, task.Path, cfg.useCommitter)
				if err != nil {
					_, _ = fmt.Fprintf(os.Stderr, "blame failed for %s: %v\n", task.Path, err)
					atomic.StoreInt32(&hadErr, 1)
					reportProgress(cfg.progress, &processed, len(selected))
					continue
				}
				for _, h := range hunks {
					aggregator.Add(h.Name, h.Commit, task.Path, h.Lines)
				}
				reportProgress(cfg.progress, &processed, len(selected))
			}
	}

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go startWorker()
	}

	for _, path := range selected {
		empty, err := IsEmptyFile(cfg.repository, cfg.revision, path)
		if err != nil {
			_, _ = fmt.Fprintf(os.Stderr, "size check failed for %s: %v\n", path, err)
			atomic.StoreInt32(&hadErr, 1)
			continue
		}
		tasks <- Task{Path: path, Empty: empty}
	}
	close(tasks)
	wg.Wait()

	return aggregator.Stats(), atomic.LoadInt32(&hadErr) == 1
}

func normalizeExtensions(values []string) map[string]struct{} {
	res := make(map[string]struct{})
	for _, v := range values {
		v = strings.TrimSpace(strings.ToLower(v))
		if v == "" {
			continue
		}
		if !strings.HasPrefix(v, ".") {
			v = "." + v
		}
		res[v] = struct{}{}
	}
	return res
}

func extensionsForLanguages(langs []string, lm LangMap) (map[string]struct{}, []string) {
	res := make(map[string]struct{})
	var unknown []string
	seen := make(map[string]struct{})
	for _, lang := range langs {
		key := strings.TrimSpace(strings.ToLower(lang))
		if key == "" {
			continue
		}
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		exts, ok := lm[key]
		if !ok {
			unknown = append(unknown, lang)
			continue
		}
		for _, ext := range exts {
			e := strings.TrimSpace(strings.ToLower(ext))
			if e == "" {
				continue
			}
			if !strings.HasPrefix(e, ".") {
				e = "." + e
			}
			res[e] = struct{}{}
		}
	}
	return res, unknown
}

func printOutput(stats []Stat, cfg config) {
	switch cfg.format {
	case formatTabular:
		w := tabwriter.NewWriter(os.Stdout, 0, 0, 1, ' ', 0)
		_, _ = fmt.Fprintln(w, "Name\tLines\tCommits\tFiles")
		for _, s := range stats {
			_, _ = fmt.Fprintf(w, "%s\t%d\t%d\t%d\n", s.Name, s.Lines, s.Commits, s.Files)
		}
		_ = w.Flush()
	case formatCSV:
		w := csv.NewWriter(os.Stdout)
		_ = w.Write([]string{"Name", "Lines", "Commits", "Files"})
		for _, s := range stats {
			_ = w.Write([]string{s.Name, fmt.Sprint(s.Lines), fmt.Sprint(s.Commits), fmt.Sprint(s.Files)})
		}
		w.Flush()
	case formatJSON:
		if stats == nil {
			_, _ = fmt.Fprint(os.Stdout, "[]")
			return
		}
		b, _ := json.Marshal(stats)
		_, _ = fmt.Fprint(os.Stdout, string(b))
	case formatJSONLines:
		enc := json.NewEncoder(os.Stdout)
		for _, s := range stats {
			_ = enc.Encode(s)
		}
	}
}

func reportProgress(enabled bool, processed *int64, total int) {
	if !enabled {
		return
	}
	n := atomic.AddInt64(processed, 1)
	_, _ = fmt.Fprintf(os.Stderr, "processed %d/%d\n", n, total)
}
