package main

import "sync"

type Stat struct {
	Name    string `json:"name"`
	Lines   int    `json:"lines"`
	Commits int    `json:"commits"`
	Files   int    `json:"files"`
}

type entry struct {
	lines   int
	commits map[string]struct{}
	files   map[string]struct{}
}

type Agg struct {
	mu   sync.Mutex
	data map[string]*entry
}

func New() *Agg {
	return &Agg{data: make(map[string]*entry)}
}

func (a *Agg) Add(name, commit, file string, lines int) {
	if name == "" {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	e, ok := a.data[name]
	if !ok {
		e = &entry{commits: make(map[string]struct{}), files: make(map[string]struct{})}
		a.data[name] = e
	}
	e.lines += lines
	if commit != "" {
		e.commits[commit] = struct{}{}
	}
	if file != "" {
		e.files[file] = struct{}{}
	}
}

func (a *Agg) Stats() []Stat {
	a.mu.Lock()
	defer a.mu.Unlock()
	res := make([]Stat, 0, len(a.data))
	for name, e := range a.data {
		res = append(res, Stat{
			Name:    name,
			Lines:   e.lines,
			Commits: len(e.commits),
			Files:   len(e.files),
		})
	}
	return res
}
