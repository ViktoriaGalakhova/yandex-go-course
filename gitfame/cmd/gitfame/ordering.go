package main

type LessFn func(a, b Stat) bool

func Make(primary string) LessFn {
	keys := []string{"lines", "commits", "files"}
	switch primary {
	case "commits":
		keys = []string{"commits", "lines", "files"}
	case "files":
		keys = []string{"files", "lines", "commits"}
	}
	return func(a, b Stat) bool {
		for _, key := range keys {
			switch key {
			case "lines":
				if a.Lines != b.Lines {
					return a.Lines > b.Lines
				}
			case "commits":
				if a.Commits != b.Commits {
					return a.Commits > b.Commits
				}
			case "files":
				if a.Files != b.Files {
					return a.Files > b.Files
				}
			}
		}
		if a.Name == b.Name {
			return false
		}
		return a.Name < b.Name
	}
}
