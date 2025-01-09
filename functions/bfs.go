package functions

// Bfs finds a path from startRoom to endRoom in an AntFarm using Breadth-First Search.
func Bfs(antfarm *AntFarm) []string {
	pathsQueue := [][]string{{antfarm.startRoom}} // holds multiple paths being explored and starts with a path containing startroom
	visited := make(map[string]bool)              //keeps track of rooms that already been visited
	visited[antfarm.startRoom] = true             //sets the satrtroom as visited to avoid redundancy/revisit

	for len(pathsQueue) > 0 { //the loop continues as long as there are pathqueues to be visited
		path := pathsQueue[0]
		pathsQueue = pathsQueue[1:] //removes the first path
		room := path[len(path)-1]   //represent the last room where path has reached
		nextPath := []string{}

		if room == antfarm.endRoom {
			return path
		}

		for _, links := range antfarm.Rooms[room].Links { //itterates over linked rooms of the current room
			if !visited[links.Name] {
				visited[links.Name] = true           //keep track of visited rooms
				nextPath = append(nextPath, path...) //appends the current path to the next path
				nextPath = append(nextPath, links.Name)
				pathsQueue = append(pathsQueue, nextPath)
			}
		}
	}
	return nil
}
