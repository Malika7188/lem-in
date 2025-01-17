package functions

import (
	"testing"
)

// TestReader tests the Reader function
func TestReader(t *testing.T) {
	filename := "tests.txt"

	// Call the Reader function
	antFarm, err := Reader(filename)
	if err != nil {
		t.Fatalf("Reader failed: %v", err)
	}

	// Validate rooms
	if len(antFarm.Rooms) != 4 {
		t.Fatalf("Expected 4 rooms, got %d", len(antFarm.Rooms))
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

	// Retrieve the rooms based on the mock data
	startRoom := antFarm.Rooms["0"]
	room2 := antFarm.Rooms["2"]
	room3 := antFarm.Rooms["3"]

	// Validate the room links
	if len(startRoom.Links) != 2 || startRoom.Links[0] != room2 || startRoom.Links[1] != room3 {
		t.Fatalf("start room should link to room2 and room3")
	}
}
