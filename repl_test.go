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
			input:    " pikaCHU hitmonlee",
			expected: []string{"pikachu", "hitmonlee"},
		},
		{
			input:    "charizard CHARIZARD chariZArd    CHARizard",
			expected: []string{"charizard", "charizard", "charizard", "charizard"},
		},
	}
	{
		for _, c := range cases {
			actual := cleanInput(c.input)
			if len(actual) != len(c.expected) {
				t.Errorf("Error: length of 'actual' not matching length of 'expected'")
			}
			for i := range actual {
				word := actual[i]
				expectedWord := c.expected[i]
				if word != expectedWord {
					t.Errorf("Error: mismatched words, %v and %v", word, expectedWord)
				}
			}
		}
	}
}
