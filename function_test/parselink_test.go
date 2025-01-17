package functions_test

import (
	"lem-in/functions"
	"testing"
)

// TestParseLink tests the ParseLink function
func TestParseLink(t *testing.T) {
	// Setup an example AntFarm
	antFarm := &functions.AntFarm{
		Rooms: map[string]*functions.Room{
			"0": {Name: "0", Links: []*functions.Room{}},
			"1": {Name: "1", Links: []*functions.Room{}},
			"2": {Name: "2", Links: []*functions.Room{}},
			"3": {Name: "3", Links: []*functions.Room{}},
		},
	}

	// Test valid link parsing
	t.Run("Valid link parsing", func(t *testing.T) {
		functions.ParseLink("0-1", antFarm)

		if len(antFarm.Rooms["0"].Links) != 1 || antFarm.Rooms["0"].Links[0] != antFarm.Rooms["1"] {
			t.Fatalf("Expected room 0 to link to room 1")
		}
		if len(antFarm.Rooms["1"].Links) != 1 || antFarm.Rooms["1"].Links[0] != antFarm.Rooms["0"] {
			t.Fatalf("Expected room 1 to link to room 0")
		}
	})

	// Test parsing a link to a non-existing room
	t.Run("Link to non-existing room", func(t *testing.T) {
		err := functions.ParseLink("0-5", antFarm)

		// Check if error was returned
		if err == nil {
			t.Fatalf("Expected ParseLink to return an error for non-existing room")
		}

		// Check if the error message is correct
		expectedErrMsg := "Error: link to nonexisting rooms"
		if err.Error() != expectedErrMsg {
			t.Errorf("Expected error message: %s, but got: %s", expectedErrMsg, err.Error())
		}
	})

	// Test parsing an invalid link format
	t.Run("Invalid link format", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Fatalf("Expected ParseLink to panic for invalid link format")
			}
		}()
		functions.ParseLink("0", antFarm)
	})

	// Test multiple valid links
	t.Run("Multiple valid links", func(t *testing.T) {
		functions.ParseLink("1-2", antFarm)
		functions.ParseLink("2-3", antFarm)

		if len(antFarm.Rooms["1"].Links) != 2 {
			t.Fatalf("Expected room 1 to have 2 links, got %d", len(antFarm.Rooms["1"].Links))
		}
		if len(antFarm.Rooms["2"].Links) != 2 {
			t.Fatalf("Expected room 2 to have 2 links, got %d", len(antFarm.Rooms["2"].Links))
		}
		if len(antFarm.Rooms["3"].Links) != 1 {
			t.Fatalf("Expected room 3 to have 1 link, got %d", len(antFarm.Rooms["3"].Links))
		}
	})
}
