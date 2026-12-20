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
	Enemies []string       `json:"enemies,omitempty"`
}

type RFCPlayerStatus struct {
	MaxHP     int    `json:"max_hp"`
	CurrentHP int    `json:"hp"`
	Attack    int    `json:"attack"`
	Defense   int    `json:"defense"`
	Status    string `json:"status"`
	GroupID   string `json:"group_id,omitempty"`
	InCombat  bool   `json:"in_combat"`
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
	Defended     bool   `json:"defended,omitempty"`
	CombatStatus string `json:"combat_status"`
	Loot         string `json:"loot,omitempty"`

	EncounterPeers []string `json:"-"`
	HostileArrival bool     `json:"-"`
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

type RFCItemStats struct {
	Attack  int `json:"attack,omitempty"`
	Defense int `json:"defense,omitempty"`
	MaxHP   int `json:"max_hp,omitempty"`
	Heal    int `json:"heal,omitempty"`
}

type RFCEntityStats struct {
	MaxHP     int `json:"max_hp"`
	CurrentHP int `json:"current_hp"`
	Attack    int `json:"attack"`
	Defense   int `json:"defense"`
}

type RFCItemDetails struct {
	Quality    string       `json:"quality"`
	Type       string       `json:"type"`
	Value      int          `json:"value"`
	Obtainable bool         `json:"obtainable"`
	Stats      RFCItemStats `json:"stats"`
}

type RFCNPCDetails struct {
	Behavior   string          `json:"behavior"`
	IsBoss     bool            `json:"is_boss,omitempty"`
	IsMerchant bool            `json:"is_merchant,omitempty"`
	Stats      *RFCEntityStats `json:"stats,omitempty"`
}

type RFCInspection struct {
	TargetType  string          `json:"target_type"`
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	Description string          `json:"description"`
	ItemDetails *RFCItemDetails `json:"item,omitempty"`
	NPCDetails  *RFCNPCDetails  `json:"npc,omitempty"`
}
