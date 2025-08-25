package domain

import "gorm.io/gorm"

type Note struct {
	gorm.Model
	Title   string `gorm:"not null"`
	Content string `gorm:"type:text;not null"`
	User    User   `gorm:"constraint:OnDelete:CASCADE;"`
	UserID  uint   `gorm:"not null;index"`
}
