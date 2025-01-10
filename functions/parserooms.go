package functions

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func ParseRoom(line string, antfarm *AntFarm, IsStart, IsEnd bool) {
	parts := strings.Fields(line)
	if len(parts) < 3 {
		fmt.Println("Invalid room format")
		os.Exit(0)
	}

	x, err := strconv.Atoi(parts[1])
	y, err1 := strconv.Atoi(parts[2])

	if err != nil || err1 != nil {
		fmt.Println("Error: Invalid Room cordinates")
		// os.Exit(0)
	}
	room := &Room{Name: parts[0], X: x, Y: y, IsStart: IsStart, IsEnd: IsEnd}
	antfarm.Rooms[room.Name] = room
	if IsStart {
		antfarm.StartRoom = room.Name
	} else if IsEnd {
		antfarm.EndRoom = room.Name
	}
}
