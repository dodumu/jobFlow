package utils

import (
	"slices"
	"strings"
	"testing"
)

func TestParseSkills(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    []string
		wantErr bool
	}{
		{"normal list", "Go, SQL, Docker", []string{"Go", "SQL", "Docker"}, false},
		{"extra spaces and empties", "  Go ,, SQL ,  ", []string{"Go", "SQL"}, false},
		{"empty input", "", nil, false},
		{"only commas", " , ,, ", nil, false},
		{"single skill", "Go", []string{"Go"}, false},
		{"skill too long", strings.Repeat("a", MaxSkillLenght+1), nil, true},
		{"too many skills", strings.Repeat("go,", MaxSkillPerJob+1), nil, true},
		{"exactly the maximum is fine", strings.Repeat("go,", MaxSkillPerJob), slices.Repeat([]string{"go"}, MaxSkillPerJob), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseSkills(tt.raw)
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tt.wantErr)
			}
			if !slices.Equal(got, tt.want) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}
