package functions_test

import (
	"lem-in/functions"
	"testing"
)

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
	path := functions.Bfs(antFarm)

	expectedPath := []string{"0", "2", "3", "1"}
	if len(path) != len(expectedPath) {
		t.Fatalf("Expected path length %d, got %d", len(expectedPath), len(path))
	}

	for i, room := range path {
		if room != expectedPath[i] {
			t.Fatalf("Expected room %s at index %d, got %s", expectedPath[i], i, room)
		}
	}
}
