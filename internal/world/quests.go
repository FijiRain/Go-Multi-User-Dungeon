package world

type QuestTarget struct {
	ID    string
	Count int
}

type Quest struct {
	ID              string
	Name            string
	Description     string
	Type            string
	GiverNPCID      string
	Repeatable      bool
	PrerequisiteIDs []string
	Target          QuestTarget
	RewardItemIDs   []string
	RewardCurrency  int
}
