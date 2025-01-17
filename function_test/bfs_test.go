package functions_test

import (
	"testing"

	"lem-in/functions"
)

// TestBfs tests the Bfs function
func TestBfs(t *testing.T) {
	// Sample ant farm setup
	antFarm := &functions.AntFarm{
		StartRoom: "0",
		EndRoom:   "1",
		Rooms: map[string]*functions.Room{
			"0": {Name: "0", Links: []*functions.Room{}},
			"1": {Name: "1", Links: []*functions.Room{}},
			"2": {Name: "2", Links: []*functions.Room{}},
			"3": {Name: "3", Links: []*functions.Room{}},
		},
	}

	// Define the room links
	antFarm.Rooms["0"].Links = []*functions.Room{antFarm.Rooms["2"]}
	antFarm.Rooms["2"].Links = []*functions.Room{antFarm.Rooms["0"], antFarm.Rooms["3"]}
	antFarm.Rooms["3"].Links = []*functions.Room{antFarm.Rooms["2"], antFarm.Rooms["1"]}
	antFarm.Rooms["1"].Links = []*functions.Room{antFarm.Rooms["3"]}

	// Test BFS
	paths := functions.Bfs(antFarm) // Assume Bfs returns [][]string
	expectedPath := []string{"0", "2", "3", "1"}

	// Find a path that matches the expected path
	found := false
	for _, path := range paths {
		if len(path) == len(expectedPath) {
			match := true
			for i, room := range path {
				if room != expectedPath[i] {
					match = false
					break
				}
			}
			if match {
				found = true
				break
			}
		}
	}

	if !found {
		t.Fatalf("Expected path %v, but it was not found in the result %v", expectedPath, paths)
	}
}
