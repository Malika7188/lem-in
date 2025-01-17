package functions

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Reader reads a file and returns an AntFarm
func Reader(filename string) (*AntFarm, error) {
	files, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("error reading file")
	}
	defer files.Close()

	scanner := bufio.NewScanner(files)
	// var antfarm AntFarm
	antfarm := &AntFarm{Rooms: make(map[string]*Room)} // Create an AntFarm struct with an empty map for storing rooms
	start, end := false, false

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" || strings.HasPrefix(line, "#") && !strings.HasPrefix(line, "##") { // Skip empty lines and comments except special commands like ##start and ##end
			continue
		}
		num, ok := IsInt(line)
		if ok {
			antfarm.AntNumber = num
		}

		if line == "##start" { //handled ##start command
			start = true

		} else if line == "##end" { //handled ##end command
			end = true

		}
		if len(strings.Fields(line)) == 3 {
			if err := ParseRoom(line, antfarm, start, end); err != nil {
				return nil, err
			}
			start, end = false, false
		} else if !strings.Contains(line, " ") && strings.Contains(line, "-") {
			if err := ParseLink(line, antfarm); err != nil {
				return nil, err
			}
		}
	}
	return antfarm, nil
}

// IsInt checks if a string can be converted to an integer
func IsInt(line string) (int, bool) {

	num, err := strconv.Atoi(line)
	if err != nil {
		return 0, false
	}
	return num, true
}
