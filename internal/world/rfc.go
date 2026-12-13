package world

type RFCRoomSummary struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Exits       map[string]string `json:"exits"`
}

type RFCRoomInfo struct {
	Room    RFCRoomSummary `json:"room"`
	Players []string       `json:"players"`
	Items   []string       `json:"items"`
	NPCs    []string       `json:"npcs"`
}

type RFCPlayerStatus struct {
	MaxHP     int    `json:"max_hp"`
	CurrentHP int    `json:"hp"`
	Status    string `json:"status"`
}

type RFCCombatLog struct {
	PlayerHP int

	TargetID string
	TargetHP int

	DamageDealt    int
	DamageReceived int

	TargetKilled bool
	CombatStatus string
}
