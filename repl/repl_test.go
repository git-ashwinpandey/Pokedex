package repl
import (
	"testing"
	"slices"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input string
		expected []string
	}{
		{
			input:    "   ",
		expected: []string{},
		},
		{
		input:    "  hello  world  ",
		expected: []string{"hello", "world"},
		},
		{
		input:    "\tfoo\tbar\t",
		expected: []string{"foo", "bar"},
		},
		{
		input:    "singleword",
		expected: []string{"singleword"},
		},
		{
		input:    " multiple   spaces  between words ",
		expected: []string{"multiple", "spaces", "between", "words"},
		},
		{
		input:    "",
		expected: []string{},
		},
	}

	for _, c := range cases {
		actual := CleanInput(c.input)
		if !slices.Equal(actual, c.expected) {
			t.Errorf("CleanInput(%q) == %v, expected %v", c.input, actual, c.expected)
		}

		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Errorf("Word %d: got %q, expected %q", i, word, expectedWord)
			}
		}
	}
}
