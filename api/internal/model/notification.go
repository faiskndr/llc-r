package model

import "time"

type Notification struct {
	ID        uint       `gorm:"column:id;primaryKey" json:"id"`
	UserID    uint       `gorm:"column:user_id;index:idx_notifications_user_read;not null" json:"user_id"`
	Title     string     `gorm:"column:title;size:150;not null" json:"title"`
	Message   string     `gorm:"column:message;size:255;not null" json:"message"`
	TargetURL *string    `gorm:"column:target_url;size:255" json:"target_url,omitempty"`
	IsRead    bool       `gorm:"column:is_read;index:idx_notifications_user_read;not null;default:false" json:"is_read"`
	ReadAt    *time.Time `gorm:"column:read_at" json:"read_at,omitempty"`
	CreatedAt time.Time  `gorm:"column:created_at;not null" json:"created_at"`

	User *User `gorm:"foreignKey:UserID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"user,omitempty"`
}

func (Notification) TableName() string {
	return "notifications"
}
