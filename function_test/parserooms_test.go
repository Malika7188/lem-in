package functions

import (
	"lem-in/functions"
	"testing"
)

// TestParseRoom tests the ParseRoom function
func TestParseRoom(t *testing.T) {
	tests := []struct {
		line              string
		IsStart           bool
		IsEnd             bool
		expectedErr       bool
		expectedStartRoom string
		expectedEndRoom   string
	}{
		// Valid room with coordinates
		{
			line: "room1 1 2", IsStart: false, IsEnd: false,
			expectedErr:       false,
			expectedStartRoom: "",
			expectedEndRoom:   "",
		},
		// Invalid room format (less than 3 parts)
		{
			line: "room1 1", IsStart: false, IsEnd: false,
			expectedErr:       true,
			expectedStartRoom: "",
			expectedEndRoom:   "",
		},
		// Invalid coordinates (non-numeric)
		{
			line: "room1 a b", IsStart: false, IsEnd: false,
			expectedErr:       true,
			expectedStartRoom: "",
			expectedEndRoom:   "",
		},
		// First start room
		{
			line: "start 1 1", IsStart: true, IsEnd: false,
			expectedErr:       false,
			expectedStartRoom: "start",
			expectedEndRoom:   "",
		},
		// Second start room - should be added (not rejected)
		{
			line: "start2 2 2", IsStart: true, IsEnd: false,
			expectedErr:       false,    // No error should be raised, since multiple start rooms are allowed
			expectedStartRoom: "start2", // The last start room added
			expectedEndRoom:   "",
		},
		// First end room
		{
			line: "end 1 1", IsStart: false, IsEnd: true,
			expectedErr:       false,
			expectedStartRoom: "", // The most recently added start room (start2)
			expectedEndRoom:   "end",
		},
		// Second end room - should be added (not rejected)
		{
			line: "end2 2 2", IsStart: false, IsEnd: true,
			expectedErr:       false,  // No error should be raised, since multiple end rooms are allowed
			expectedStartRoom: "",     // The most recently added start room (start2)
			expectedEndRoom:   "end2", // The last end room added
		},
	}

	// Run tests
	for _, tt := range tests {
		t.Run(tt.line, func(t *testing.T) {
			antfarm := &functions.AntFarm{Rooms: make(map[string]*functions.Room)}
			err := functions.ParseRoom(tt.line, antfarm, tt.IsStart, tt.IsEnd)

			// Check if error matches expectation
			if (err != nil) != tt.expectedErr {
				t.Errorf("Expected error: %v, but got: %v", tt.expectedErr, err != nil)
			}

			// Check the start room
			if antfarm.StartRoom != tt.expectedStartRoom && err == nil {
				t.Errorf("Expected StartRoom: %s, but got: %s", tt.expectedStartRoom, antfarm.StartRoom)
			}

			// Check the end room
			if antfarm.EndRoom != tt.expectedEndRoom && err == nil {
				t.Errorf("Expected EndRoom: %s, but got: %s", tt.expectedEndRoom, antfarm.EndRoom)
			}
		})
	}
}
