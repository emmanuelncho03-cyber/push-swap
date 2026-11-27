package stack

// Les noms des opérations acceptées par le langage push-swap.
const (
	OpPA  = "pa"
	OpPB  = "pb"
	OpSA  = "sa"
	OpSB  = "sb"
	OpSS  = "ss"
	OpRA  = "ra"
	OpRB  = "rb"
	OpRR  = "rr"
	OpRRA = "rra"
	OpRRB = "rrb"
	OpRRR = "rrr"
)

// Operations contient toutes les opérations dans un ordre stable.
var Operations = [...]string{
	OpSA, OpSB, OpSS,
	OpPA, OpPB,
	OpRA, OpRB, OpRR,
	OpRRA, OpRRB, OpRRR,
}

// State représente les piles a et b. L'indice zéro est le sommet de chaque pile.
type State struct {
	A []int
	B []int
}

// New crée un état avec les valeurs fournies dans la pile a.
func New(values []int) State {
	return State{A: append([]int(nil), values...)}
}

// Clone renvoie une copie indépendante de l'état.
func (s State) Clone() State {
	return State{
		A: append([]int(nil), s.A...),
		B: append([]int(nil), s.B...),
	}
}

// Apply exécute une instruction. La méthode renvoie false si son nom ne fait
// pas partie du langage push-swap.
func (s *State) Apply(operation string) bool {
	switch operation {
	case OpPA:
		push(&s.A, &s.B)
	case OpPB:
		push(&s.B, &s.A)
	case OpSA:
		swap(s.A)
	case OpSB:
		swap(s.B)
	case OpSS:
		swap(s.A)
		swap(s.B)
	case OpRA:
		rotate(s.A)
	case OpRB:
		rotate(s.B)
	case OpRR:
		rotate(s.A)
		rotate(s.B)
	case OpRRA:
		reverseRotate(s.A)
	case OpRRB:
		reverseRotate(s.B)
	case OpRRR:
		reverseRotate(s.A)
		reverseRotate(s.B)
	default:
		return false
	}

	return true
}

// IsSorted indique si a est triée par ordre croissant et si b est vide.
func (s State) IsSorted() bool {
	if len(s.B) != 0 {
		return false
	}

	for i := 1; i < len(s.A); i++ {
		if s.A[i-1] > s.A[i] {
			return false
		}
	}

	return true
}

func push(destination, source *[]int) {
	if len(*source) == 0 {
		return
	}

	*destination = append([]int{(*source)[0]}, *destination...)
	*source = (*source)[1:]
}

func swap(values []int) {
	if len(values) < 2 {
		return
	}
	values[0], values[1] = values[1], values[0]
}

func rotate(values []int) {
	if len(values) < 2 {
		return
	}

	first := values[0]
	copy(values, values[1:])
	values[len(values)-1] = first
}

func reverseRotate(values []int) {
	if len(values) < 2 {
		return
	}

	last := values[len(values)-1]
	copy(values[1:], values[:len(values)-1])
	values[0] = last
}
