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
	ID          uint       `gorm:"primaryKey" json:"id"`
	UserID      uint       `gorm:"not null;index:idx_user_status_priority,priority:1" json:"user_id"`
	Title       string     `gorm:"type:varchar(120);not null" json:"title"`
	Description string     `gorm:"type:text" json:"description"`
	GroupName   string     `gorm:"type:varchar(50);default:'默认分组';index" json:"group_name"`
	Status      int8       `gorm:"not null;default:0;index:idx_user_status_priority,priority:2" json:"status"`
	Priority    int8       `gorm:"not null;default:1;index:idx_user_status_priority,priority:3" json:"priority"` // 1低 2中 3高
	DueDate     *time.Time `json:"due_date"`
	//确定task表和tags表的多对多关系通过反射机制完成。三个信息：
	//1，外层结构体名字  task
	//2，tags类型是 []Tag切片，
	//3，task_tags指定表的名字
	Tags      []Tag          `gorm:"many2many:task_tags;" json:"tags"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
	/* 调用 db.AutoMigrate(&model.Task{}) 或查询 &task 时，GORM 会像 X 光机一样把整个 Task 结构体从头到尾扫一遍，拼出完整的关系图：

	怎么知道左边是 tasks 表？（看线索 1：宿主结构体）
	  这行字段定义写在 type Task struct { ... } 里面。GORM 用反射一扫，
	立刻知道自己当前正在解析的结构体叫 Task，于是按默认命名规则（转小写 + 复数）锁定左边的表是 tasks，
	找到它的主键 ID，推导出连线表里的左列叫 task_id。

	怎么知道右边是 tags 表？（看线索 2：字段的 Go 类型）
	  GORM 接着扫到 Tags []Tag 这一行。注意，它看的不是字段名 Tags，而是后面的类型 []Tag（哪怕你把字段名
	改成 Labels []Tag，效果也完全一样）。反射告诉 GORM：“这个字段是个切片，里面装的是 Tag 结构体”，
	于是 GORM 顺藤摸瓜去扫描 Tag 结构体，锁定右边的表是 tags，找到 Tag 的主键 ID，推导出连线表里的右列
	叫 tag_id。

	那 many2many:task_tags; 到底起了什么作用？（看线索 3：指令与命名）
	  这个标签只做两件事：告诉 GORM “请按多对多模式处理（不要在 tasks 表里建 tags 列）”，
	以及“你帮我生成的那张连线表，名字请叫做 task_tags”。 */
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
