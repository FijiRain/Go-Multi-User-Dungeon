package world

type ItemStats struct {
	Attack  int
	Defense int
	MaxHP   int
	Heal    int
}

type Item struct {
	ID          string
	Name        string
	Quality     string
	Description string
	Type        string
	Value       int
	Obtainable  bool

	ItemStats
}
