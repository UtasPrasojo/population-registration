package models

import "time"

type Reporting struct {
	ID            uint      `gorm:"primaryKey"`
	ReportingCode string    `json:"reporting_code"`
	ReportedID    uint      `json:"reported_id"`
	ServiceStatus string    `json:"service_status"`
	ReportingDate time.Time `json:"reporting_date"`
	Reported      Reported  `gorm:"foreignKey:ReportedID"`
}


type Vulnerable struct {
	ID              uint `gorm:"primaryKey"`
	VulnerabilityID uint `json:"vulnerability_id"`
	ReportedID      uint `json:"reported_id"`
}

// Tabel pivot untuk SpecialReporter
type SpecialReporter struct {
	ID             uint `gorm:"primaryKey"`
	SpecialNeedsID uint `json:"special_needs_id"`
	ReportedID     uint `json:"reported_id"`
}