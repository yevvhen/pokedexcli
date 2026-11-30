package main

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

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
	}

	for _, c := range cases {
		actual := cleanInput(c.input)
		if len(actual) != len(c.expected) {
			t.Errorf("expected len: %v, got: %v", c.expected, actual)
		}
		for i := range actual {
			word := actual[i]
			excpectedWord := c.expected[i]

			diff := cmp.Diff(word, excpectedWord)
			if diff != "" {
				t.Error(diff)
			}
		}
	}
}
