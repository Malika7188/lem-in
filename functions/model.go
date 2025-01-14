package functions

type Room struct {
	Name    string
	X, Y    int
	Links   []*Room
	IsStart bool
	IsEnd   bool
}

type AntFarm struct {
	AntNumber int
	Rooms     map[string]*Room
	StartRoom string
	EndRoom   string
}
