package model

import "time"

//标签表，按用户隔离，同一用户下标签名唯一
type Tag struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null;uniqueIndex:uk_user_tag" json:"user_id"`
	Name      string    `gorm:"type:varchar(32);not null;uniqueIndex:uk_user_tag" json:"name"`
	Color     string    `gorm:"type:varchar(16);default:'#3B82F6'" json:"color"`
	CreatedAt time.Time `json:"created_at"`
}
