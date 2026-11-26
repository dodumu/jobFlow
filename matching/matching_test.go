package matching

import (
	"slices"
	"testing"
)

func TestScore(t *testing.T) {
	tests := []struct {
		name        string
		required    []string
		have        []string
		wantScore   int
		wantMatched []string
		wantMissing []string
	}{
		{
			name:        "full match",
			required:    []string{"go", "sql"},
			have:        []string{"go", "sql", "docker"},
			wantScore:   100,
			wantMatched: []string{"go", "sql"},
		},
		{
			name:        "partial match shows the gap",
			required:    []string{"go", "sql", "docker", "redis"},
			have:        []string{"go", "sql"},
			wantScore:   50,
			wantMatched: []string{"go", "sql"},
			wantMissing: []string{"docker", "redis"},
		},
		{
			name:        "no match",
			required:    []string{"go"},
			have:        []string{"python"},
			wantScore:   0,
			wantMissing: []string{"go"},
		},
		{
			name:        "case and spaces do not matter",
			required:    []string{"  Go ", "SQL"},
			have:        []string{"go", "sql"},
			wantScore:   100,
			wantMatched: []string{"Go", "SQL"}, // changed: capitalised
		},
		{
			name:        "duplicates and blanks are ignored",
			required:    []string{"go", "GO", "", "  "},
			have:        []string{"go"},
			wantScore:   100,
			wantMatched: []string{"go"},
		},
		{
			name:      "job with no required skills scores zero",
			required:  nil,
			have:      []string{"go"},
			wantScore: 0,
		},
		{
			name:        "candidate with no skills",
			required:    []string{"go", "sql", "docker"},
			have:        nil,
			wantScore:   0,
			wantMissing: []string{"go", "sql", "docker"},
		},
		{
			name:        "score rounds down",
			required:    []string{"go", "sql", "docker"},
			have:        []string{"go", "sql"},
			wantScore:   66,
			wantMatched: []string{"go", "sql"}, // back to lowercase
			wantMissing: []string{"docker"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Score(tt.required, tt.have)

			if got.Score != tt.wantScore {
				t.Errorf("score = %d, want %d", got.Score, tt.wantScore)
			}
			if !slices.Equal(got.Matched, tt.wantMatched) {
				t.Errorf("matched = %v, want %v", got.Matched, tt.wantMatched)
			}
			if !slices.Equal(got.Missing, tt.wantMissing) {
				t.Errorf("missing = %v, want %v", got.Missing, tt.wantMissing)
			}
		})
	}
}
