package models

// Gender model
type Gender struct {
	ID         uint   `gorm:"primaryKey"`
	GenderName string `json:"gender_name"`
}

// Relation model
type Relation struct {
	ID             uint   `gorm:"primaryKey"`
	RelationStatus string `json:"relation_status"`
}

// Vulnerability model
type Vulnerability struct {
	ID                uint   `gorm:"primaryKey"`
	VulnerabilityName string `json:"vulnerability_name"`
}

// SpecialNeeds model
type SpecialNeeds struct {
	ID               uint   `gorm:"primaryKey"`
	SpecialNeedsName string `json:"special_needs_name"`
}