package solver

import (
	"sort"
	"strings"

	"push-swap/internal/stack"
)

const exactSearchLimit = 6

type searchNode struct {
	state stack.State
	prev  string
	op    string
}

// Sort renvoie les instructions qui trient des entiers distincts par ordre
// croissant. Pour les petites listes, la méthode trouve une suite minimale;
// pour les listes plus grandes, elle utilise un tri radix binaire par rang.
func Sort(values []int) []string {
	if len(values) < 2 {
		return nil
	}

	ranks := compress(values)
	if len(ranks) <= exactSearchLimit {
		return shortest(ranks)
	}

	return radix(ranks)
}

func compress(values []int) []int {
	// Les rangs conservent l'ordre, même si les entiers sont très éloignés.
	ordered := append([]int(nil), values...)
	sort.Ints(ordered)

	rankByValue := make(map[int]int, len(ordered))
	for rank, value := range ordered {
		rankByValue[value] = rank
	}

	ranks := make([]int, len(values))
	for i, value := range values {
		ranks[i] = rankByValue[value]
	}
	return ranks
}

func shortest(ranks []int) []string {
	// La file explore les suites par longueur : la première solution trouvée
	// utilise donc le moins d'opérations possible.
	initial := stack.New(ranks)
	initialKey := stateKey(initial)
	goal := make([]int, len(ranks))
	for i := range goal {
		goal[i] = i
	}
	goalKey := stateKey(stack.New(goal))
	if initialKey == goalKey {
		return nil
	}

	nodes := map[string]searchNode{
		initialKey: {state: initial},
	}
	queue := []string{initialKey}
	for head := 0; head < len(queue); head++ {
		currentKey := queue[head]
		current := nodes[currentKey]

		for _, operation := range stack.Operations {
			next := current.state.Clone()
			next.Apply(operation)
			nextKey := stateKey(next)
			if _, visited := nodes[nextKey]; visited {
				continue
			}

			nodes[nextKey] = searchNode{
				state: next,
				prev:  currentKey,
				op:    operation,
			}
			if nextKey == goalKey {
				return reconstruct(nodes, initialKey, goalKey)
			}
			queue = append(queue, nextKey)
		}
	}

	return nil
}

func reconstruct(nodes map[string]searchNode, initialKey, goalKey string) []string {
	path := make([]string, 0)
	for key := goalKey; key != initialKey; {
		node := nodes[key]
		path = append(path, node.op)
		key = node.prev
	}

	for left, right := 0, len(path)-1; left < right; left, right = left+1, right-1 {
		path[left], path[right] = path[right], path[left]
	}
	return path
}

func stateKey(state stack.State) string {
	// Cette clé distingue les valeurs et leur pile pour reconnaître un état déjà vu.
	var key strings.Builder
	key.Grow(len(state.A) + len(state.B) + 1)
	for _, value := range state.A {
		key.WriteByte(byte(value + 1))
	}
	key.WriteByte(0)
	for _, value := range state.B {
		key.WriteByte(byte(value + 1))
	}
	return key.String()
}

func radix(ranks []int) []string {
	state := stack.New(ranks)
	instructions := make([]string, 0, len(ranks)*8)
	emit := func(operation string) {
		state.Apply(operation)
		instructions = append(instructions, operation)
	}

	maxRank := len(ranks) - 1
	for bit := 0; maxRank > 0; bit++ {
		// Pour ce bit, les 0 vont dans b et les 1 tournent dans a.
		mask := 1 << bit
		count := len(state.A)
		for i := 0; i < count; i++ {
			if state.A[0]&mask == 0 {
				emit(stack.OpPB)
			} else {
				emit(stack.OpRA)
			}
		}

		for len(state.B) > 0 {
			emit(stack.OpPA)
		}
		maxRank >>= 1
	}

	return instructions
}
