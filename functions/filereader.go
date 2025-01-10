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
	// var antfarm AntFarm
	antfarm := &AntFarm{Rooms: make(map[string]*Room)} // Create an AntFarm struct with an empty map for storing rooms 
	parsingInput := false // Flag to indicate if we are currently parsing room input.

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" || strings.HasPrefix(line, "#") && !strings.HasPrefix(line, "##") { // Skip empty lines and comments except special commands like ##start and ##end
			continue
		}
		if line == "##start" { //handled ##start command
			parsingInput = true // Set flag for parsing the next line as the start room
			if scanner.Scan() {
				line = scanner.Text() // Get the next line containing the start room details

				if err := ParseRoom(line, antfarm, true, false); err != nil {
					return nil, err
				} // Parse the start room.
			}

		} else if line == "##end" { //handled ##end command
			parsingInput = true
			if scanner.Scan() {
				line = scanner.Text()
				if err := ParseRoom(line, antfarm, false, true); err != nil {
					return nil, err
				}
			}

		}
		if parsingInput && len(strings.Fields(line)) == 3 {
			if err := ParseRoom(line, antfarm, false, false); err != nil {
				return nil, err
			}
		} else if !strings.Contains(line, " ") && strings.Contains(line, "-") {
			if err:= ParseLink(line, antfarm); err != nil {
				return nil, err
			}
		}
	}
	return antfarm, nil
}
