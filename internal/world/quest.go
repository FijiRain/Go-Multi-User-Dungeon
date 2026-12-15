package world

type QuestTarget struct {
	ID    string
	Count int
}

type QuestDialogue struct {
	Available string
	Ongoing   string
	Submit    string
	Complete  string
}

type Quest struct {
	ID              string

	Name            string
	Description     string
	Type            string

	GiverNPCID      string
	RecipientNPCID  string

	Repeatable      bool
	PrerequisiteIDs []string

	Target          QuestTarget
	RewardItemIDs   []string
	RewardCurrency  int

	Dialogue        QuestDialogue
}
