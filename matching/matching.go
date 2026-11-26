package matching

import "strings"

type Result struct {
	Score   int
	Matched []string
	Missing []string
}

func key(skill string) string {
	return strings.ToLower(strings.TrimSpace(skill))
}

func Score(required, have []string) Result {

	haveSet := make(map[string]bool)
	for _, skill := range have {
		if k := key(skill); k != "" {
			haveSet[k] = true
		}
	}

	var result Result
	seen := make(map[string]bool)

	total := 0

	for _, raw := range required {
		k := key(raw)
		if k == "" || seen[k] {
			continue
		}
		seen[k] = true
		total++

		name := strings.TrimSpace(raw)
		if haveSet[k] {
			result.Matched = append(result.Matched, name)
		} else {
			result.Missing = append(result.Missing, name)
		}
	}
	if total > 0 {
		result.Score = len(result.Matched) * 100 / total
	}
	return result
}
