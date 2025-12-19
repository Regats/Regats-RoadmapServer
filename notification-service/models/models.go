package models

import (
	"time"

	"gorm.io/gorm"
)

type Notification struct {
	ID        uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID    uint           `gorm:"not null;index;column:user_id" json:"user_id"`
	Type      string         `gorm:"type:varchar(50);not null;column:type" json:"type"`
	Title     string         `gorm:"type:varchar(200);not null;column:title" json:"title"`
	Message   string         `gorm:"type:text;not null;column:message" json:"message"`
	IsRead    bool           `gorm:"default:false;column:is_read" json:"is_read"`
	Metadata  string         `gorm:"type:jsonb;column:metadata" json:"metadata,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type EmailLog struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	To        string    `gorm:"type:varchar(200);not null;column:to" json:"to"`
	Subject   string    `gorm:"type:varchar(200);not null;column:subject" json:"subject"`
	Body      string    `gorm:"type:text;not null;column:body" json:"body"`
	Status    string    `gorm:"type:varchar(50);not null;column:status" json:"status"`
	Error     string    `gorm:"type:text;column:error" json:"error,omitempty"`
	SentAt    time.Time `gorm:"column:sent_at" json:"sent_at"`
	CreatedAt time.Time `json:"created_at"`
}

type Event struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	EventType string    `gorm:"type:varchar(100);not null;index;column:event_type" json:"event_type"`
	EntityID  uint64    `gorm:"not null;index;column:entity_id" json:"entity_id"`
	UserID    uint      `gorm:"index;column:user_id" json:"user_id"`
	Data      string    `gorm:"type:jsonb;column:data" json:"data"`
	CreatedAt time.Time `json:"created_at"`
}

func (n Notification) TableName() string {
	return "notifications"
}

func (e EmailLog) TableName() string {
	return "email_logs"
}

func (e Event) TableName() string {
	return "events"
}

func MigrateAll(db *gorm.DB) error {
	return db.AutoMigrate(
		&Notification{},
		&EmailLog{},
		&Event{},
	)
}
