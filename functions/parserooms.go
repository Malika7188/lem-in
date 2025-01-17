package functions

import (
	"fmt"
	"strconv"
	"strings"
)

// ParseRoom parses a room from a string
func ParseRoom(line string, antfarm *AntFarm, IsStart, IsEnd bool) error {
	parts := strings.Fields(line)
	if len(parts) < 3 {
		return fmt.Errorf("invalid room format")
	}

	x, err := strconv.Atoi(parts[1])
	y, err1 := strconv.Atoi(parts[2])

	if err != nil || err1 != nil {
		return fmt.Errorf("error: invalid room cordinates")
	}
	room := &Room{Name: parts[0], X: x, Y: y, IsStart: IsStart, IsEnd: IsEnd}
	antfarm.Rooms[room.Name] = room
	if IsStart {
		if antfarm.StartRoom != "" {
			return fmt.Errorf("multiple start rooms not allowed")
		}
		antfarm.StartRoom = room.Name
	} else if IsEnd {
		if antfarm.EndRoom != "" {
			return fmt.Errorf("multiple end rooms not allowed")
		}
		antfarm.EndRoom = room.Name
	}

	return nil
}
