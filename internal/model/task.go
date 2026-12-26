package model

import (
	"time"

	"gorm.io/gorm"
)

// 任务状态常量：0待办 / 1进行中 / 2已完成
const (
	TaskStatusTodo       int8 = 0
	TaskStatusInProgress int8 = 1
	TaskStatusDone       int8 = 2
)

// 任务表  gorm:"..."（数据库规则） json:"..."（接口返回规则）
type Task struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	UserID      uint           `gorm:"not null;index:idx_user_status_priority,priority:1" json:"user_id"`
	Title       string         `gorm:"type:varchar(120);not null" json:"title"`
	Description string         `gorm:"type:text" json:"description"`
	GroupName   string         `gorm:"type:varchar(50);default:'默认分组';index" json:"group_name"`
	Status      int8           `gorm:"not null;default:0;index:idx_user_status_priority,priority:2" json:"status"`
	Priority    int8           `gorm:"not null;default:1;index:idx_user_status_priority,priority:3" json:"priority"` // 1低 2中 3高
	DueDate     *time.Time     `json:"due_date"`
	Tags        []Tag          `gorm:"many2many:task_tags;" json:"tags"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

// TaskLog 任务状态流转操作日志（后续在事务中与状态更新同步写入）
type TaskLog struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	TaskID     uint      `gorm:"not null;index" json:"task_id"`
	UserID     uint      `gorm:"not null;index" json:"user_id"`
	FromStatus int8      `gorm:"not null" json:"from_status"`
	ToStatus   int8      `gorm:"not null" json:"to_status"`
	Remark     string    `gorm:"type:varchar(255)" json:"remark"`
	CreatedAt  time.Time `json:"created_at"`
}
