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

func Paths(path [][]string) [][]string {

	chosenPaths := [][]string{path[0]}

	for i := 1; i < len(path); i++ {
		if CompareRooms(chosenPaths, path[i]) {
			chosenPaths = append(chosenPaths, path[i])
		}
	}
	return chosenPaths
}

func CompareRooms(chosenPaths [][]string, path []string) bool {
	for _, v := range chosenPaths {
		for j := 1; j < len(v)-1; j++ {
			for k := 1; k < len(path)-1; k++ {
				if v[j] == path[k] {
					return false
				}
			}
		}
	}
	return true
}

func PlaceAnts(path [][]string, ants int) map[int][]int{
	antsOnPath := make(map[int][]int)

	ant := 1
	for ants > 0 {
		if PlaceRecursive(path, antsOnPath,0,ant) {
			ants--
			ant++
		}
	}
	return antsOnPath
}

func PlaceRecursive(path [][]string, antsOnPath map[int][]int, index int, ant int) bool {
	if ant == 1 || index == len(path)-1 {
		antsOnPath[index] = append(antsOnPath[index], ant)
		return true
	}
	if len(path[index]) + len(antsOnPath[index]) <= len(path[index+1]) + len(antsOnPath[index+1]) {
		antsOnPath[index] = append(antsOnPath[index], ant)
		return true
	} else {
		if PlaceRecursive(path, antsOnPath,index+1,ant) {
			return true
		}
	}
	return false
}
