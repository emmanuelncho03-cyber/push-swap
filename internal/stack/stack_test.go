package stack

import (
	"reflect"
	"testing"
)

func TestApplyInstructions(t *testing.T) {
	tests := []struct {
		name  string
		state State
		op    string
		want  State
	}{
		{name: "pa", state: State{A: []int{2}, B: []int{1, 3}}, op: OpPA, want: State{A: []int{1, 2}, B: []int{3}}},
		{name: "pb", state: State{A: []int{1, 2}, B: []int{3}}, op: OpPB, want: State{A: []int{2}, B: []int{1, 3}}},
		{name: "sa", state: State{A: []int{2, 1}, B: []int{4}}, op: OpSA, want: State{A: []int{1, 2}, B: []int{4}}},
		{name: "sb", state: State{A: []int{4}, B: []int{2, 1}}, op: OpSB, want: State{A: []int{4}, B: []int{1, 2}}},
		{name: "ss", state: State{A: []int{2, 1}, B: []int{4, 3}}, op: OpSS, want: State{A: []int{1, 2}, B: []int{3, 4}}},
		{name: "ra", state: State{A: []int{1, 2, 3}, B: []int{4}}, op: OpRA, want: State{A: []int{2, 3, 1}, B: []int{4}}},
		{name: "rb", state: State{A: []int{1}, B: []int{4, 5, 6}}, op: OpRB, want: State{A: []int{1}, B: []int{5, 6, 4}}},
		{name: "rr", state: State{A: []int{1, 2, 3}, B: []int{4, 5}}, op: OpRR, want: State{A: []int{2, 3, 1}, B: []int{5, 4}}},
		{name: "rra", state: State{A: []int{1, 2, 3}, B: []int{4}}, op: OpRRA, want: State{A: []int{3, 1, 2}, B: []int{4}}},
		{name: "rrb", state: State{A: []int{1}, B: []int{4, 5, 6}}, op: OpRRB, want: State{A: []int{1}, B: []int{6, 4, 5}}},
		{name: "rrr", state: State{A: []int{1, 2, 3}, B: []int{4, 5}}, op: OpRRR, want: State{A: []int{3, 1, 2}, B: []int{5, 4}}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			state := test.state.Clone()
			if !state.Apply(test.op) {
				t.Fatalf("Apply(%q) rejected a valid instruction", test.op)
			}
			if !reflect.DeepEqual(state, test.want) {
				t.Fatalf("state after %q = %#v, want %#v", test.op, state, test.want)
			}
		})
	}
}

func TestApplyRejectsUnknownInstruction(t *testing.T) {
	state := New([]int{2, 1})
	if state.Apply("rotate") {
		t.Fatal("Apply() accepted an unknown instruction")
	}
	if !reflect.DeepEqual(state.A, []int{2, 1}) {
		t.Fatalf("unknown instruction changed stack a: %v", state.A)
	}
}

func TestIsSortedRequiresEmptyB(t *testing.T) {
	if !New([]int{1, 2, 3}).IsSorted() {
		t.Fatal("sorted stack a with empty b should be sorted")
	}
	if (State{A: []int{1, 3}, B: []int{2}}).IsSorted() {
		t.Fatal("state with a non-empty b should not be sorted")
	}
	if (State{A: []int{2, 1}}).IsSorted() {
		t.Fatal("out-of-order stack a should not be sorted")
	}
}
