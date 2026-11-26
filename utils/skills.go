package utils

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

const (
	MaxSkillPerJob = 15
	MaxSkillLenght = 40
)

func ParseSkills(raw string) ([]string, error) {
	var skills []string

	for _, part := range strings.Split(raw, ",") {
		skill := strings.TrimSpace(part)

		if skill == "" {
			continue
		}
		if utf8.RuneCountInString(skill) > MaxSkillLenght {
			return nil, fmt.Errorf("each skill must be at most %d characters", MaxSkillLenght)
		}
		skills = append(skills, skill)
	}
	if len(skills) > MaxSkillPerJob {
		return nil, fmt.Errorf("please list at most %d skilss", MaxSkillPerJob)
	}
	return skills, nil
}
