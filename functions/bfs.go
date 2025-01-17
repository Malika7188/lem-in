package functions

import (
	"fmt"
	"os"
)

// Bfs finds a path from startRoom to endRoom in an AntFarm using Breadth-First Search.
func Bfs(antfarm *AntFarm) [][]string {
	paths := [][]string{}
	pathsQueue := [][]string{{antfarm.StartRoom}} // holds multiple paths being explored and starts with a path containing startroom

	for len(pathsQueue) > 0 { // the loop continues as long as there are pathqueues to be visited
		path := pathsQueue[0]
		pathsQueue = pathsQueue[1:] // removes the first path
		room := path[len(path)-1]   // represent the last room where path has reached

		// if room == antfarm.EndRoom {
		// 	return path
		// }
		visited := make(map[string]bool) // keeps track of rooms that already been visited

		for _, v := range path {
			visited[v] = true
		}

		if antfarm.Rooms[room] == nil {
			continue
		}

		for _, links := range antfarm.Rooms[room].Links { // iterates over linked rooms of the current room
			nextPath := []string{}
			if !visited[links.Name] {
				visited[links.Name] = true           // keep track of visited rooms
				nextPath = append(nextPath, path...) // appends the current path to the next path
				nextPath = append(nextPath, links.Name)
				if links.Name == antfarm.EndRoom {
					paths = append(paths, nextPath)
					continue
				}
				pathsQueue = append(pathsQueue, nextPath)
			}
		}
	}
	if len(paths) == 0 {
		fmt.Println("Error: No valid path")
		os.Exit(0)
	}
	return paths
}
