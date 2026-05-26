package main

import (
	"path/filepath"
	"strings"

	"gitlab.com/slon/shad-go/gitfame/configs"
)

type LangMap map[string][]string

func LanguageMap() (LangMap, error) {
	m, err := configs.LoadLanguageExtensions()
	if err != nil {
		return nil, err
	}
	return m, nil
}

type Matcher struct {
	exts     map[string]struct{}
	langExt  map[string]struct{}
	exclude  []string
	restrict []string
}

func NewMatcher(exts, langExt map[string]struct{}, exclude, restrict []string) Matcher {
	return Matcher{exts: exts, langExt: langExt, exclude: exclude, restrict: restrict}
}

func (m Matcher) Match(path string) bool {
	if len(m.restrict) > 0 {
		matched := false
		for _, pat := range m.restrict {
			if globMatch(pat, path) {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}
	for _, pat := range m.exclude {
		if globMatch(pat, path) {
			return false
		}
	}
	ext := strings.ToLower(filepath.Ext(path))
	if len(m.exts) > 0 {
		if _, ok := m.exts[ext]; !ok {
			return false
		}
	}
	if len(m.langExt) > 0 {
		if _, ok := m.langExt[ext]; !ok {
			return false
		}
	}
	return true
}

func globMatch(pattern, name string) bool {
	pat := strings.TrimSpace(pattern)
	if pat == "" {
		return false
	}
	ok, err := filepath.Match(pat, name)
	return err == nil && ok
}
