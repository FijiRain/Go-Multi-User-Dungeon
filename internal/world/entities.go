package world


type EntityStats struct {
	MaxHP int
	CurrentHP int
	Attack int
	Defense int
}

type NPC struct {
	ID string
	Name string
	Description string
	Behavior string
	IsMerchant bool
	IsQuestGiver bool
	Dialogue []string
	Stats EntityStats
	DropID string
	ShopItemIDs []string
}
