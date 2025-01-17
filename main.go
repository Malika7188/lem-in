package main

import (
	"fmt"
	"os"

	"lem-in/functions"
)

// func main() {
// 	if len(os.Args) < 2 || len(os.Args) > 2 {
// 		fmt.Println("invalid input")
// 		return
// 	}

// 	antfarm, err := functions.Reader(os.Args[1])
// 	if err != nil {
// 		fmt.Printf("%v\n", err)
// 		return
// 	}
// 	// fmt.Println(*antfarm.Rooms["2"].Links[1])

// 	// for _, antf := range antfarm.Rooms {
// 	// 	fmt.Printf("%s, %d, %d\n", antf.Name, antf.X, antf.Y)
// 	// }
// 	path := functions.Bfs(antfarm)
// 	if path == nil {
// 		fmt.Println("ERROR: no path from start to end")
// 		return
// 	}
// 	// fmt.Println(path)

// 	res := functions.Paths(path)
// 	// fmt.Println()
// 	// fmt.Println(res)
// 	antsOnPath := functions.PlaceAnts(res, antfarm.AntNumber)
// 	fmt.Println(antsOnPath)
// }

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

	path := functions.Bfs(antfarm)
	if path == nil {
		fmt.Println("ERROR: no path from start to end")
		return
	}

	res := functions.Paths(path)
	// fmt.Println(res)
	if len(res) == 0 {
		fmt.Println("No paths found.")
		return
	}

	// Print the input content as required
	fmt.Println(antfarm.AntNumber)
	fmt.Println("##start")
	fmt.Printf("%s %d %d\n", antfarm.StartRoom, antfarm.Rooms[antfarm.StartRoom].X, antfarm.Rooms[antfarm.StartRoom].Y)
	for _, room := range antfarm.Rooms {
		if room.Name != antfarm.StartRoom && room.Name != antfarm.EndRoom {
			fmt.Printf("%s %d %d\n", room.Name, room.X, room.Y)
		}
	}
	fmt.Println("##end")
	fmt.Printf("%s %d %d\n", antfarm.EndRoom, antfarm.Rooms[antfarm.EndRoom].X, antfarm.Rooms[antfarm.EndRoom].Y)
	for _, room := range antfarm.Rooms {
		for _, link := range room.Links {
			if link.Name > room.Name {
				fmt.Printf("%s-%s\n", room.Name, link.Name)
			}
		}
	}
	fmt.Println()

	// Simulate and print the movements of ants
	functions.AntsMoves(res, antfarm.AntNumber)
}
