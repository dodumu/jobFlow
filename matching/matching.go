package matching

import "strings"

type Result struct {
	Score   int
	Matched []string
	Missing []string
}

func normalize(skills []string) []string {
	seen := make(map[string]bool)
	var cleaned []string

	for _, skill := range skills {
		skill = strings.ToLower(strings.TrimSpace(skill))
		if skill == "" || seen[skill] {
			continue
		}
		seen[skill] = true
		cleaned = append(cleaned, skill)
	}
	return cleaned
}

func Score(required, have []string) Result {
	requiredSkills := normalize(required)

	haveSet := make(map[string]bool)
	for _, skill := range normalize(have) {
		haveSet[skill] = true
	}

	var result Result
	for _, skill := range requiredSkills {
		if haveSet[skill] {
			result.Matched = append(result.Matched, skill)
		} else {
			result.Missing = append(result.Missing, skill)
		}
	}

	if len(requiredSkills) > 0 {
		result.Score = len(result.Matched) * 100 / len(requiredSkills)
	}
	return result
}
