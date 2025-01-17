# Ant Farm Pathfinding and Simulation

This project implements a Breadth-First Search (BFS) algorithm to find paths in an ant farm and simulates the movement of ants through these paths. The project is divided into several components, including pathfinding, ant movement simulation, and input parsing.

## Overview

The project is designed to simulate the movement of ants through a network of rooms (nodes) connected by links (edges). The primary goal is to find the shortest paths from the start room to the end room using BFS and then simulate the movement of ants through these paths.

## Components
### BFS Pathfinding

The Bfs function implements the Breadth-First Search algorithm to find all possible paths from the start room to the end room in the ant farm. It returns a list of paths, where each path is a list of room names.

### Ant Movement Simulation

The AntsMoves function simulates the movement of ants through the paths found by the BFS algorithm. It prints the step-by-step movement of each ant.

### Path Selection

The Paths function selects a set of non-overlapping paths from the list of all paths found by BFS. It ensures that the selected paths do not share any intermediate rooms.

### Input Parsing

The Reader function reads the input file and constructs the ant farm structure. It parses the number of ants, rooms, and links between rooms.

## Usage
### Clone the Repository
To get started, clone the project repository to your local machine using the following command:

```git clone https://learn.zone01kisumu.ke/git/masman/lem-in.git```

**Prepare Input File:** Create a text file that describes the ant farm. The file should include the number of ants, rooms, and links between rooms. Example:

```5
##start
start_room 0 0
##end
end_room 1 1
roomA 2 2
roomB 3 3
start_room-roomA
roomA-roomB
roomB-end_room
```

### Run the Program
To run the program, navigate to the project directory and execute the following command:
```bash 
go run main.go file.txt
```

The file.txt being your input file. You can use any other file instead of file.txt.

Given the input file above, the program will output the step-by-step movement of ants from the start room to the end room.

```
L1-roomA
L1-roomB L2-roomA
L1-end_room L2-roomB L3-roomA
L2-end_room L3-roomB L4-roomA
L3-end_room L4-roomB L5-roomA
L4-end_room L5-roomB
L5-end_room
```
## License
This project is licensed under the MIT License.
