package functions_test

import (
	"lem-in/functions"
	"testing"
)

func TestReader(t *testing.T) {
	filename := "testdata/sample_input.txt"
	antFarm, err := functions.Reader(filename)
	if err != nil {
		t.Fatalf("Reader failed: %v", err)
	}

	// Validate rooms
	if len(antFarm.Rooms) != 3 {
		t.Fatalf("Expected 3 rooms, got %d", len(antFarm.Rooms))
	}

	startRoom := antFarm.Rooms["start"]
	endRoom := antFarm.Rooms["end"]
	room1 := antFarm.Rooms["room1"]

	// Check if start and end rooms are correctly identified
	if antFarm.StartRoom != "start" {
		t.Fatalf("Expected start room to be 'start', got %s", antFarm.StartRoom)
	}
	if antFarm.EndRoom != "end" {
		t.Fatalf("Expected end room to be 'end', got %s", antFarm.EndRoom)
	}

	// Validate room links
	if len(startRoom.Links) != 1 || startRoom.Links[0] != room1 {
		t.Fatalf("start room should link to room1")
	}
	if len(room1.Links) != 2 || room1.Links[0] != startRoom || room1.Links[1] != endRoom {
		t.Fatalf("room1 should link to start and end rooms")
	}
	if len(endRoom.Links) != 1 || endRoom.Links[0] != room1 {
		t.Fatalf("end room should link to room1")
	}
}
