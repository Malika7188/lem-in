package functions

import (
	"fmt"
	"strings"
)

// ParseLink parses a link between two rooms
func ParseLink(line string, antfarm *AntFarm) error {
	parts := strings.Split(line, "-")

	if len(parts) < 2 {
		return fmt.Errorf("invalid room parts")
	}
	room1, room2 := parts[0], parts[1]

	if antfarm.Rooms[room1] == nil || antfarm.Rooms[room2] == nil {
		return fmt.Errorf("ERROR: invalid data format")
	}

	antfarm.Rooms[room1].Links = append(antfarm.Rooms[room1].Links, antfarm.Rooms[room2])
	antfarm.Rooms[room2].Links = append(antfarm.Rooms[room2].Links, antfarm.Rooms[room1])

	return nil
}
