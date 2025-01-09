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
