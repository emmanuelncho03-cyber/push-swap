package solver

import (
	"math/rand"
	"testing"

	"push-swap/internal/stack"
)

func TestSortAllPermutationsUpToFive(t *testing.T) {
	for size := 1; size <= 5; size++ {
		values := make([]int, size)
		for i := range values {
			values[i] = i - size/2
		}

		var visit func(int)
		visit = func(index int) {
			if index == len(values) {
				assertSorts(t, values)
				return
			}

			for i := index; i < len(values); i++ {
				values[index], values[i] = values[i], values[index]
				visit(index + 1)
				values[index], values[i] = values[i], values[index]
			}
		}
		visit(0)
	}
}

func TestSortLargerInputs(t *testing.T) {
	for _, size := range []int{6, 7, 100, 500} {
		values := make([]int, size)
		for i := range values {
			values[i] = (i - size/2) * 37
		}
		rand.New(rand.NewSource(int64(size))).Shuffle(len(values), func(i, j int) {
			values[i], values[j] = values[j], values[i]
		})
		assertSorts(t, values)
	}
}

func TestSortHandlesIntegerExtremes(t *testing.T) {
	maxInt := int(^uint(0) >> 1)
	minInt := -maxInt - 1
	values := []int{minInt, 0, maxInt, -17, 42, -1}
	assertSorts(t, values)
}

func assertSorts(t *testing.T, values []int) {
	t.Helper()

	state := stack.New(values)
	for index, instruction := range Sort(values) {
		if !state.Apply(instruction) {
			t.Fatalf("Sort(%v) returned invalid instruction %q at index %d", values, instruction, index)
		}
	}
	if !state.IsSorted() {
		t.Fatalf("Sort(%v) left an unsorted state: a=%v b=%v", values, state.A, state.B)
	}
}
