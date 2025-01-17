package functions_test

import (
	"lem-in/functions"
	"testing"
)

// TestReader tests the Reader function
func TestReader(t *testing.T) {
	filename := "../file.txt"
	antFarm, err := functions.Reader(filename)
	if err != nil {
		t.Fatalf("Reader failed: %v", err)
	}

	// Validate rooms
	if len(antFarm.Rooms) != 4 {
		t.Fatalf("Expected 4 rooms, got %d", len(antFarm.Rooms))
	}

	// Check if start and end rooms are correctly identified
	if antFarm.StartRoom != "0" {
		t.Fatalf("Expected start room to be '0', got %s", antFarm.StartRoom)
	}
	if antFarm.EndRoom != "1" {
		t.Fatalf("Expected end room to be '1', got %s", antFarm.EndRoom)
	}

	// Validate room links
	startRoom := antFarm.Rooms["0"]
	endRoom := antFarm.Rooms["1"]
	room2 := antFarm.Rooms["2"]
	room3 := antFarm.Rooms["3"]

	if len(startRoom.Links) != 1 || startRoom.Links[0] != room2 {
		t.Fatalf("start room should link to room2")
	}
	if len(room2.Links) != 2 || room2.Links[0] != startRoom || room2.Links[1] != room3 {
		t.Fatalf("room2 should link to start and room3")
	}
	if len(room3.Links) != 2 || room3.Links[0] != room2 || room3.Links[1] != endRoom {
		t.Fatalf("room3 should link to room2 and end room")
	}
	if len(endRoom.Links) != 1 || endRoom.Links[0] != room3 {
		t.Fatalf("end room should link to room3")
	}
}
