package models

import "time"

type Reporter struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	ReporterName   string    `json:"reporter_name"`
	PhoneNumber    string    `json:"phone_number"`
	RelationID     uint      `json:"relation_id"`
	NationalNumber string    `json:"national_number"`
}

type Reported struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	ReportedName    string    `json:"reported_name"`
	ReporterID      uint      `json:"reporter_id"`
	GenderID        uint      `json:"gender_id"`
	FatherName      string    `json:"father_name"`
	MotherName      string    `json:"mother_name"`
	PlaceOfBirth    string    `json:"place_of_birth"`
	DateOfBirth     time.Time `json:"date_of_birth"`
	Address         string    `json:"address"`
	SubdistrictID   uint      `json:"subdistrict_id"`
	FacePhoto       string    `json:"face_photo"`
	FamilyCard      string    `json:"family_card"`
	BirthCertified  string    `json:"birth_certified"`
	DegreeCertified string    `json:"degree_certified"`
	IdentityCard    string    `json:"identity_card"`
	AnotherDocs     string    `json:"another_docs"`
}