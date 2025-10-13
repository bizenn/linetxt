package linetxt

import (
	"bufio"
	"errors"
	"reflect"
	"strings"
	"testing"
)

type input struct {
	first string
	rest  string
}

func TestMultiLineText(t *testing.T) {
	tests := []struct {
		name     string
		input    input
		expected []string
		error    error
	}{
		{
			name: "empty input",
			input: input{
				first: "",
				rest:  "",
			},
			expected: []string{""},
			error:    nil,
		},
		{
			name: "single line",
			input: input{
				first: "Hello, World!",
				rest:  "",
			},
			expected: []string{"Hello, World!"},
			error:    nil,
		},
		{
			name: "corrupted multiline (no ending quote)",
			input: input{
				first: "\"This is a test",
				rest:  "of multiline text\nwithout an ending quote\n",
			},
			expected: nil,
			error:    ErrUnexpectedEOF,
		},
		{
			name: "single line with escaped quote",
			input: input{
				first: "This is a test with an escaped quote \"\" here",
				rest:  "",
			},
			expected: []string{"This is a test with an escaped quote \" here"},
			error:    nil,
		},
		{
			name: "single line starting with escaped quote",
			input: input{
				first: "\"\"This is a test with an escaped quote at the start",
				rest:  "",
			},
			expected: []string{"\"This is a test with an escaped quote at the start"},
			error:    nil,
		},
		{
			name: "single line ending with escaped quote",
			input: input{
				first: "This is a test with an escaped quote at the end\"\"",
				rest:  "",
			},
			expected: []string{"This is a test with an escaped quote at the end\""},
			error:    nil,
		},
		{
			name: "multiline with ending quote",
			input: input{
				first: "\"This is a test",
				rest:  "of multiline text\nwith an ending quote\"\n",
			},
			expected: []string{"This is a test", "of multiline text", "with an ending quote"},
			error:    nil,
		},
		{
			name: "multiline with escaped quotes",
			input: input{
				first: "\"This is a test",
				rest:  "of multiline text\nwith an escaped quote \"\" here\"\n",
			},
			expected: []string{"This is a test", "of multiline text", "with an escaped quote \" here"},
			error:    nil,
		},
		{
			name: "multiline with escaped quotes in first line",
			input: input{
				first: "\"This is a test with an escaped quote \"\" here",
				rest:  "and continues here\"\n",
			},
			expected: []string{"This is a test with an escaped quote \" here", "and continues here"},
			error:    nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scanner := bufio.NewScanner(strings.NewReader(tt.input.rest))
			result, err := MultiLineText(scanner, tt.input.first)
			if !errors.Is(err, tt.error) {
				t.Errorf("MultiLineText(%q, scanner) error = %v; want %v", tt.input.first, err, tt.error)
				return
			}
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("MultiLineText(%q, scanner) = %#v; want %#v", tt.input.first, result, tt.expected)
			}
		})
	}
}
