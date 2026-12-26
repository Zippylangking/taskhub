package model

import (
	"time"

	"gorm.io/gorm"
)

// Markdown 笔记表，同样支持多对多标签检索
type Note struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	UserID    uint           `gorm:"not null;index" json:"user_id"`
	Title     string         `gorm:"type:varchar(120);not null" json:"title"`
	Content   string         `gorm:"type:longtext" json:"content"` // 存放 Markdown 原文
	Tags      []Tag          `gorm:"many2many:note_tags;" json:"tags"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
