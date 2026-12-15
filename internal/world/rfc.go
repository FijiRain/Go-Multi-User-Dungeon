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
	GroupID   string `json:"group_id"`
}

type RFCCombatLog struct {
	PlayerHP    int `json:"player_hp"`
	PlayerMaxHP int `json:"player_max_hp"`

	TargetID    string `json:"target_id"`
	TargetHP    int    `json:"target_hp"`
	TargetMaxHP int    `json:"target_max_hp"`

	DamageDealt    int `json:"damage_dealt"`
	DamageReceived int `json:"damage_received"`

	TargetKilled bool   `json:"target_killed"`
	CombatStatus string `json:"combat_status"`
}

type RFCItemUse struct {
	ItemID string `json:"item_id"`
	Effect int    `json:"effect"`
}

type RFCQuestStatus struct {
	QuestID   string `json:"quest_id"`
	QuestName string `json:"quest_name"`

	Target            string `json:"target"`
	TargetRequirement int    `json:"target_requirement"`
	CurrentProgress   int    `json:"current_progress"`
}

type RFCQuestSubmission struct {
	QuestID   string `json:"quest_id"`
	QuestName string `json:"quest_name"`

	RewardItems    []string `json:"reward_items"`
	RewardCurrency int      `json:"reward_currency"`
}

type RFCTransaction struct {
	MerchantID       string `json:"merchant_id"`
	MerchantName     string `json:"merchant_name"`
	MerchantDialogue string `json:"merchant_dialogue"`

	ItemID   string `json:"item_id"`
	ItemName string `json:"item_name"`

	PlayerBalance int `json:"player_balance"`
	Gain          int `json:"gain"`
}
