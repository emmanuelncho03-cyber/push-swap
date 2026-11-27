package parser

import (
	"reflect"
	"testing"
)

func TestParseArgs(t *testing.T) {
	values, err := ParseArgs([]string{"3  -2", "+10\t0"})
	if err != nil {
		t.Fatalf("ParseArgs returned an error: %v", err)
	}

	want := []int{3, -2, 10, 0}
	if !reflect.DeepEqual(values, want) {
		t.Fatalf("ParseArgs() = %v, want %v", values, want)
	}
}

func TestParseArgsRejectsInvalidAndDuplicateValues(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{name: "non-integer", args: []string{"1 two 3"}},
		{name: "duplicate across arguments", args: []string{"4 8", "04"}},
		{name: "integer overflow", args: []string{"999999999999999999999999999999"}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := ParseArgs(test.args); err == nil {
				t.Fatal("ParseArgs() expected an error")
			}
		})
	}
}

func TestParseArgsAllowsEmptyArguments(t *testing.T) {
	values, err := ParseArgs([]string{"", " \t"})
	if err != nil {
		t.Fatalf("ParseArgs returned an error: %v", err)
	}
	if len(values) != 0 {
		t.Fatalf("ParseArgs() = %v, want no values", values)
	}
}
