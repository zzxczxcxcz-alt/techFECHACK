package models

import (
	"time"

	"gorm.io/gorm"
)

type Student struct {
	ID    uint   `json:"id"`
	Name  string `json:"name"`
	Group string `json:"group"`
}

type User struct {
	gorm.Model
	Name         string `gorm:"size:50" json:"full_name"`
	Email        string `gorm:"uniqueIndex" json:"email"`
	Password     string `gorm:"password" json:"-"`
	Role         string `gorm:"size:20;default:student" json:"role"` // admin, curator, headman, student
	Phone        string `gorm:"size:20" json:"phone"`
	Telegram     string `gorm:"size:50" json:"telegram"`
	Group        string `gorm:"size:20" json:"group"`         // Номер группы, например "ИС-202"
	HeadmanGroup string `gorm:"size:20" json:"headman_group"` // Группа, за которую отвечает староста

}

type Attendance struct {
	ID          uint      `gorm:"primaryKey"`
	UserID      uint      `gorm:"not null"`
	Date        time.Time `gorm:"type:date"`
	HoursMissed int       `gorm:"default:0"`
	Reason      string    `gorm:"size:255"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type Groupfromcur struct {
	gorm.Model
	Name  string `gorm:"size:50" json:"full_name"`
	Group string `gorm:"size:20" json:"group"`
}

type ChatMessage struct {
	ID         uint   `gorm:"primaryKey"`
	SenderID   uint   `gorm:"index;not null"`
	ReceiverID uint   `gorm:"index;not null"`
	Content    string `gorm:"type:text;not null"`
	CreatedAt  time.Time
}
