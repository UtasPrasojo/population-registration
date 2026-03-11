package models

type District struct {
	ID           uint   `gorm:"primaryKey" json:"id"`
	DistrictCode string `json:"district_code"`
	DistrictName string `json:"district_name"`
}

type Subdistrict struct {
	ID              uint   `gorm:"primaryKey" json:"id"`
	DistrictId      uint   `json:"district_id"`
	SubdistrictCode string `json:"subdistrict_code"`
	SubdistrictName string `json:"subdistrict_name"`
	District        District `gorm:"foreignKey:DistrictID"`
}