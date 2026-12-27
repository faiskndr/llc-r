package model

import "time"

type Bookmark struct {
	ID        uint      `gorm:"column:id;primaryKey" json:"id"`
	UserID    uint      `gorm:"column:user_id;uniqueIndex:uq_bookmarks_user_unit;not null" json:"user_id"`
	UnitID    uint      `gorm:"column:unit_id;uniqueIndex:uq_bookmarks_user_unit;not null" json:"unit_id"`
	Note      *string   `gorm:"column:note;size:255" json:"note,omitempty"`
	CreatedAt time.Time `gorm:"column:created_at;not null" json:"created_at"`

	User *User       `gorm:"foreignKey:UserID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"user,omitempty"`
	Unit *LessonUnit `gorm:"foreignKey:UnitID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"unit,omitempty"`
}

func (Bookmark) TableName() string {
	return "bookmarks"
}
