package functions

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func Reader(filename string) (*AntFarm, error) {
	files, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("error reading file")
		// os.Exit(0)
	}
	defer files.Close()

	scanner := bufio.NewScanner(files)
	antfarm := &AntFarm{Rooms: make(map[string]*Room)}
	parsingInput := false

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" || strings.HasPrefix(line, "#") && !strings.HasPrefix(line, "##") {
			continue
		}
		if line == "##start" {
			parsingInput = true
			if scanner.Scan() {
				line = scanner.Text()
				// parsingInput = true
				parseRoom(line, antfarm, true, false)
			}

		} else if line == "##end" {
			parsingInput = true
			if scanner.Scan() {
				line = scanner.Text()
				parseRoom(line, antfarm, false, true)
			}

		}
		if parsingInput && len(strings.Fields(line)) == 3 {
			parseRoom(line, antfarm, false, false)
		} else if !strings.Contains(line, " ") && strings.Contains(line, "-") {
			ParseLink(line, antfarm)
		}
	}
	return antfarm, nil
}

// func parseRoom(line string, antfarm *AntFarm, IsStart, IsEnd bool) {
// 	parts := strings.Fields(line)
// 	if len(parts) < 3 {
// 		fmt.Println("Invalid room format")
// 		os.Exit(0)
// 	}

// 	x, err := strconv.Atoi(parts[1])
// 	y, err1 := strconv.Atoi(parts[2])

// 	if err != nil || err1 != nil {
// 		fmt.Println("Error: Invalid Room cordinates")
// 		// os.Exit(0)
// 	}
// 	room := &Room{Name: parts[0], X: x, Y: y, IsStart: IsStart, IsEnd: IsEnd}
// 	antfarm.Rooms[room.Name] = room
// 	if IsStart {
// 		antfarm.startRoom = room.Name
// 	} else if IsEnd {
// 		antfarm.endRoom = room.Name
// 	}
// }

// func parseLink(line string, antfarm *AntFarm) {
// 	parts := strings.Split(line, "-")

// 	if len(parts) < 2 {
// 		fmt.Println("invalid room parts")
// 		os.Exit(0)
// 	}
// 	room1, room2 := parts[0], parts[1]

//		if antfarm.Rooms[room1] == nil || antfarm.Rooms[room2] == nil {
//			fmt.Println("Error: link to nonexisting rooms")
//		}
//		antfarm.Rooms[room1].Links = append(antfarm.Rooms[room1].Links, antfarm.Rooms[room2])
//		antfarm.Rooms[room2].Links = append(antfarm.Rooms[room2].Links, antfarm.Rooms[room1])
//	}
// func Bfs(antfarm *AntFarm) []string {
// 	queue := [][]string{{antfarm.startRoom}}
// 	visited := make(map[string]bool)
// 	visited[antfarm.startRoom] = true

// 	for len(queue) > 0 {
// 		path := queue[0]
// 		queue = queue[1:]
// 		room := path[len(path)-1]

// 		if room == antfarm.endRoom {
// 			return path
// 		}

// 		for _, link := range antfarm.Rooms[room].Links {
// 			if !visited[link.Name] {
// 				visited[link.Name] = true
// 				nextPath := append([]string{}, path...)
// 				nextPath = append(nextPath, link.Name)
// 				queue = append(queue, nextPath)
// 			}
// 		}
// 	}
// 	return nil
// }
