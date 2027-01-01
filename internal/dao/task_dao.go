package dao

import (
	"github.com/Zippylangking/taskhub/internal/model"
	"gorm.io/gorm"
)

type TaskDAO struct {
	db *gorm.DB
}

func NewTaskDAO(db *gorm.DB) *TaskDAO {
	return &TaskDAO{db: db}
}

// Create 创建任务，并自动把 task.Tags 里的关联关系写入 task_tags 中间表
func (d *TaskDAO) Create(task *model.Task) error {
	// 关键细节 Omit("Tags.*")：
	// 告诉 GORM：“往 tasks 表插新任务，再往 task_tags 中间表插连线记录，
	// 但千万别去重新创建或修改 tags 表本身（因为标签早就存在了）！”
	return d.db.Omit("tags.*").Create(task).Error
}

// GetByIDAndUserID 根据任务 ID 和用户 ID 查询单条任务详情（带出它绑定的所有标签）
func (d *TaskDAO) GetByIDAndUserID(id, userID uint) (*model.Task, error) {
	var task model.Task

	// 关键细节 Preload("Tags")（预加载）：
	// tasks 表本身没有存标签，如果不写 Preload("Tags")，查出来的 task.Tags 会是空的！
	// 加上它，GORM 会自动帮你去查 task_tags 和 tags 表，把贴在这个任务上的标签全部塞进 task.Tags 里
	err := d.db.Preload("Tags").Where("id= ? AND user_id= ?", id, userID).First(&task).Error
	if err != nil {
		return nil, err
	}
	return &task, nil
}

// Update 更新 tasks 主表的字段（不碰标签关联）
func (d *TaskDAO) Update(task *model.Task) error {
	//Save(task) 会根据 task.ID 往 MySQL 发一条 UPDATE 语句
	return d.db.Omit("Tags").Save(task).Error
	//为什么要套一层 Omit("Tags")？
	//Save(task) 默认太热心了，不仅会更新 tasks 表，
	// 还会顺手去翻口袋里的 Tags。加上 Omit("Tags") 就是告诉 GORM：“这次只更新 tasks 主表本身的字段，
	// 先别碰标签！”
}

// ReplaceTags 用新的标签列表，替换该任务在 task_tags 中间表里的所有旧关联
func (d *TaskDAO) ReplaceTags(task *model.Task, tags []model.Tag) error {
	return d.db.Model(task).Omit("Tags.*").Association("Tags").Replace(tags)
	//Model(task)：明确主角是谁——“我要操作的是 ID=1 的这个任务”。

	//Omit("Tags.*")：保护 tags 主表——“只准动 task_tags 连线表，不准修改或新建 tags 表里的标签本体”。

	//Association("Tags")：定位到书包里的 Tags 口袋（对应 task_tags 中间表）。

	//Replace(newTags)：把旧连线换成新连线！
}

// DeleteByIDAndUserID 软删除当前用户的指定任务
// 返回值：(受影响行数, 错误)
func (d *TaskDAO) DeleteByIDAndUserID(id, userID uint) (int64, error) {
	result := d.db.Where("id=? AND user_id=?", id, userID).Delete(&model.Task{})
	return result.RowsAffected, result.Error
}
