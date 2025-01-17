package functions

import (
	"fmt"
	"strings"
)

// AntsMoves prints the correct movements of ants from room to room
func AntsMoves(paths [][]string, ants int) {
	antPositions := make([]int, ants)      // Track current step of each ant in its path
	occupiedRooms := make(map[string]bool) // Track occupied rooms
	moveCount := 0

	for moveMade := true; moveMade; {
		moves := []string{}
		moveMade = false
		moveCount++

		for ant := 0; ant < ants; ant++ {
			if len(paths) == 0 || len(paths[ant%len(paths)]) == 0 {
				continue
			}

			currentPath := paths[ant%len(paths)]
			currentPos := antPositions[ant]

			if currentPos < len(currentPath)-1 {
				nextRoom := currentPath[currentPos+1]
				if !occupiedRooms[nextRoom] || nextRoom == currentPath[len(currentPath)-1] {
					// Move ant to next position
					antPositions[ant]++
					move := fmt.Sprintf("L%d-%s", ant+1, nextRoom)
					moves = append(moves, move)
					occupiedRooms[nextRoom] = true
					moveMade = true
				}
			}
		}

		// Reset room occupancy except for the final room
		for room := range occupiedRooms {
			if room != paths[0][len(paths[0])-1] {
				delete(occupiedRooms, room)
			}
		}

		if len(moves) > 0 {
			fmt.Println(strings.Join(moves, " "))
		}
	}
}

// Paths selects a set of non-overlapping paths
func Paths(path [][]string) [][]string {
	chosenPaths := [][]string{path[0]}

	for i := 1; i < len(path); i++ {
		if CompareRooms(chosenPaths, path[i]) {
			chosenPaths = append(chosenPaths, path[i])
		}
	}
	return chosenPaths
}

// CompareRooms checks if a path is non-overlapping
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

// PlaceAnts places ants on paths
func PlaceAnts(path [][]string, ants int) map[int][]int {
	antsOnPath := make(map[int][]int)

	ant := 1
	for ants > 0 {
		if PlaceRecursive(path, antsOnPath, 0, ant) {
			ants--
			ant++
		}
	}
	return antsOnPath
}

// PlaceRecursive places an ant on a path
func PlaceRecursive(path [][]string, antsOnPath map[int][]int, index int, ant int) bool {
	if ant == 1 || index == len(path)-1 {
		antsOnPath[index] = append(antsOnPath[index], ant)
		return true
	}
	if len(path[index])+len(antsOnPath[index]) <= len(path[index+1])+len(antsOnPath[index+1]) {
		antsOnPath[index] = append(antsOnPath[index], ant)
		return true
	} else {
		if PlaceRecursive(path, antsOnPath, index+1, ant) {
			return true
		}
	}
	return false
}
