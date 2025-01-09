package functions

import (
	"fmt"
	"strings"
)

func AntsMoves(direction []string, ants int) {
	path := make([]int, ants)

	for {
		moved := false
		moves := []string{}

		for i := 0; i < ants; i++ {
			if path[i] != len(direction)-1 {
				path[i]++
				moves = append(moves, fmt.Sprintf("L%d-%s", i+1, direction[path[i]]))
				moved = true
			}
		}
		if len(moves) > 0 {
			fmt.Println(strings.Join(moves, " "))
		}
		if !moved {
			break
		}
	}
}
