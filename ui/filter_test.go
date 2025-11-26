package ui

import "testing"

func TestCheckConditionStringIsCaseSensitive(t *testing.T) {
	row := map[string]interface{}{
		"Name": "UPPER",
		"name": "lower",
	}

	tests := []struct {
		name      string
		condition string
		want      bool
	}{
		{
			name:      "exact uppercase column matches",
			condition: "Name=UPPER",
			want:      true,
		},
		{
			name:      "exact lowercase column matches",
			condition: "name=lower",
			want:      true,
		},
		{
			name:      "mismatched case does not fallback",
			condition: "name=UPPER",
			want:      false,
		},
		{
			name:      "unknown casing does not match any column",
			condition: "NAME=UPPER",
			want:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := checkConditionString(row, tt.condition); got != tt.want {
				t.Fatalf("checkConditionString(%q) = %v, want %v", tt.condition, got, tt.want)
			}
		})
	}
}

func TestCheckConditionLike(t *testing.T) {
	row := map[string]interface{}{
		"name": "Alice",
		"code": "AB12",
	}

	tests := []struct {
		name      string
		condition string
		want      bool
	}{
		{
			name:      "prefix wildcard",
			condition: "name like A%",
			want:      true,
		},
		{
			name:      "suffix wildcard",
			condition: "name like %ce",
			want:      true,
		},
		{
			name:      "infix wildcard",
			condition: "name like %lic%",
			want:      true,
		},
		{
			name:      "single character wildcard",
			condition: "code like A_12",
			want:      true,
		},
		{
			name:      "case insensitive match",
			condition: "name like a%",
			want:      true,
		},
		{
			name:      "non matching pattern",
			condition: "name like B%",
			want:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := checkConditionString(row, tt.condition); got != tt.want {
				t.Fatalf("checkConditionString(%q) = %v, want %v", tt.condition, got, tt.want)
			}
		})
	}
}
