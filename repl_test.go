package main

import "testing"

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "Charmander Bulbasaur PIKACHU",
			expected: []string{"charmander", "bulbasaur", "pikachu"},
		},
		{
			input:    "   ONE   two THREE   ",
			expected: []string{"one", "two", "three"},
		},
	}

		for _, c := range cases {
		actual := cleanInput(c.input)

		// Check length first
		if len(actual) != len(c.expected) {
			t.Errorf("length mismatch: got %d, want %d", len(actual), len(c.expected))
			continue
		}

		// Check each word
		for i := range actual {
			if actual[i] != c.expected[i] {
				t.Errorf("at index %d: got %s, want %s", i, actual[i], c.expected[i])
			}
		}
	}
}

