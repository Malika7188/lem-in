package main

import (
	"fmt"
	"lem-in/functions"
	"os"
)

func main() {
	if len(os.Args) < 2 || len(os.Args) > 2 {
		fmt.Println("invalid input")
		return
	}

	antfarm, err := functions.Reader(os.Args[1])
	if err != nil {
		fmt.Printf("%v\n", err)
		return
	}

	for _, antf := range antfarm.Rooms {
		fmt.Printf("%s, %d, %d\n", antf.Name, antf.X, antf.Y)
	}
	path := functions.Bfs(antfarm)
	if path == nil {
		fmt.Println("ERROR: no path from start to end")
		return
	}
}
