package functions_test

import (
	"lem-in/functions"
	"os"
	"testing"
)

func TestReader(t *testing.T) {
	// Create a temporary input file for testing
	inputData := `
		##start
		start_room 0 0
		##end
		end_room 10 10
		middle_room 5 5
		start_room-middle_room
		middle_room-end_room
	`
	tmpFile, err := os.CreateTemp("", "antfarm_test_*.txt")
	if err != nil {
		t.Fatalf("Failed to create temporary file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	_, err = tmpFile.WriteString(inputData)
	if err != nil {
		t.Fatalf("Failed to write to temporary file: %v", err)
	}
	tmpFile.Close()

	// Test the Reader function
	antFarm, err := functions.Reader(tmpFile.Name())
	if err != nil {
		t.Fatalf("Reader returned an error: %v", err)
	}

	// Validate the contents of the AntFarm
	if antFarm == nil {
		t.Fatal("Reader returned a nil AntFarm")
	}

	// Check that all rooms are present
	if len(antFarm.Rooms) != 3 {
		t.Fatalf("Expected 3 rooms, got %d", len(antFarm.Rooms))
	}

	// Check specific room properties
	startRoom := antFarm.Rooms["start_room"]
	if startRoom == nil || !startRoom.IsStart {
		t.Fatal("start_room is missing or not marked as the start")
	}

	endRoom := antFarm.Rooms["end_room"]
	if endRoom == nil || !endRoom.IsEnd {
		t.Fatal("end_room is missing or not marked as the end")
	}

	middleRoom := antFarm.Rooms["middle_room"]
	if middleRoom == nil {
		t.Fatal("middle_room is missing")
	}

	// Check room connections
	if len(startRoom.Links) != 1 || startRoom.Links[0] != middleRoom {
		t.Fatal("start_room is not linked correctly")
	}
	if len(middleRoom.Links) != 2 || middleRoom.Links[0] != startRoom || middleRoom.Links[1] != endRoom {
		t.Fatal("middle_room is not linked correctly")
	}
	if len(endRoom.Links) != 1 || endRoom.Links[0] != middleRoom {
		t.Fatal("end_room is not linked correctly")
	}
}
