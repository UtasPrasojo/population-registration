package models

type Admin struct {
	ID                uint   `gorm:"primaryKey"`
	Username          string `gorm:"unique" json:"username"`
	Email             string `gorm:"unique" json:"email"`
	Password          string `json:"-"`
	PhoneNumber       string `json:"phone_number"`
	ResetPasswordLink string `json:"reset_password_link"`
}