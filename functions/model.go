package functions

// Room represents a node in the graph
type Room struct {
	Name    string
	X, Y    int
	Links   []*Room
	IsStart bool
	IsEnd   bool
}

// AntFarm represents the graph
type AntFarm struct {
	AntNumber int
	Rooms     map[string]*Room
	StartRoom string
	EndRoom   string
}
