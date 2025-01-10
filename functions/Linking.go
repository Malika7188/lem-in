package functions

import (
	"fmt"
	"os"
	"strings"
)

func ParseLink(line string, antfarm *AntFarm) error{
	parts := strings.Split(line, "-")

	if len(parts) < 2 {
		fmt.Println("invalid room parts")
		os.Exit(0)
	}
	room1, room2 := parts[0], parts[1]

	if antfarm.Rooms[room1] == nil || antfarm.Rooms[room2] == nil {
		fmt.Println("Error: link to nonexisting rooms")
		return fmt.Errorf("link to nonexisting rooms")
	}
	antfarm.Rooms[room1].Links = append(antfarm.Rooms[room1].Links, antfarm.Rooms[room2])
	antfarm.Rooms[room2].Links = append(antfarm.Rooms[room2].Links, antfarm.Rooms[room1])

	return nil
}
