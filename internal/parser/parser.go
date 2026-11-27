package parser

import (
	"errors"
	"strconv"
	"strings"
)

// ErrInvalidInput indique qu'un argument n'est pas un entier ou qu'une valeur
// apparaît plusieurs fois.
var ErrInvalidInput = errors.New("liste d'entiers invalide")

// ParseArgs analyse les entiers contenus dans un ou plusieurs arguments
// séparés par des espaces et rejette les doublons.
func ParseArgs(args []string) ([]int, error) {
	values := make([]int, 0)
	seen := make(map[int]struct{})

	for _, argument := range args {
		for _, token := range strings.Fields(argument) {
			value, err := strconv.Atoi(token)
			if err != nil {
				return nil, ErrInvalidInput
			}

			if _, exists := seen[value]; exists {
				return nil, ErrInvalidInput
			}
			seen[value] = struct{}{}
			values = append(values, value)
		}
	}

	return values, nil
}
