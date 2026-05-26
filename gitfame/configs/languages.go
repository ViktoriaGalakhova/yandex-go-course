package configs

import (
	"encoding/json"
	"strings"
)

var languageExtensionsJSON []byte

type languageEntry struct {
	Name       string   `json:"name"`
	Extensions []string `json:"extensions"`
}

var defaultLanguageExtensions = map[string][]string{
	"go":         {".go"},
	"gopher":     {".gopher"},
	"markdown":   {".md", ".markdown"},
	"yaml":       {".yaml", ".yml"},
	"c++":        {".c++", ".cpp", ".cc", ".cxx", ".hpp", ".hh", ".h++", ".hxx"},
	"json":       {".json"},
	"javascript": {".js"},
}

func LoadLanguageExtensions() (map[string][]string, error) {
	if len(languageExtensionsJSON) == 0 {
		return normalizeLanguageMap(defaultLanguageExtensions), nil
	}

	var rawMap map[string][]string
	if err := json.Unmarshal(languageExtensionsJSON, &rawMap); err == nil && len(rawMap) > 0 {
		return normalizeLanguageMap(rawMap), nil
	}

	var entries []languageEntry
	if err := json.Unmarshal(languageExtensionsJSON, &entries); err != nil {
		return normalizeLanguageMap(defaultLanguageExtensions), nil
	}

	tmp := make(map[string][]string, len(entries))
	for _, entry := range entries {
		tmp[entry.Name] = entry.Extensions
	}

	if len(tmp) == 0 {
		return normalizeLanguageMap(defaultLanguageExtensions), nil
	}

	return normalizeLanguageMap(tmp), nil
}

func normalizeLanguageMap(raw map[string][]string) map[string][]string {
	result := make(map[string][]string, len(raw))
	for name, list := range raw {
		key := strings.ToLower(strings.TrimSpace(name))
		if key == "" {
			continue
		}
		seen := make(map[string]struct{})
		for _, ext := range list {
			e := strings.ToLower(strings.TrimSpace(ext))
			if e == "" {
				continue
			}
			if !strings.HasPrefix(e, ".") {
				e = "." + e
			}
			if _, ok := seen[e]; ok {
				continue
			}
			seen[e] = struct{}{}
			result[key] = append(result[key], e)
		}
		if _, ok := result[key]; !ok {
			result[key] = nil
		}
	}
	return result
}
