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

// TaskListFilter 封装列表查询的所有筛选与分页条件
type TaskListFilter struct {
	UserID    uint
	Status    *int8  // 为什么用指针？因为 0 是合法的“待办”状态！nil 才表示“不按状态筛选”
	GroupName string // 空字符串 "" 表示“不按分组筛选”
	TagID     uint   // 0 表示“不按标签筛选”（数据库主键 ID 从 1 开始）
	Page      int
	PageSize  int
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

// List 多条件筛选 + 优先级排序 + 分页查询任务列表
// 返回值：(当前页任务切片, 符合条件的总条数, 错误)
func (d *TaskDAO) List(filter TaskListFilter) ([]model.Task, int64, error) {
	// 1. 搭地基：无论前端传什么，永远先锁死“只能查当前用户自己的任务”
	// 注意写成 tasks.user_id（带表名前缀）：防止后面 JOIN 别的表时，两张表有同名列导致 MySQL 报错
	query := d.db.Model(&model.Task{}).Where("tasks.user_id=?", filter.UserID)

	// 2. 动态叠积木：前端传了哪个条件，就拼上哪个 WHERE / JOIN
	if filter.Status != nil {
		query = query.Where("tasks.status=?", *filter.Status)
	}
	if filter.GroupName != "" {
		query = query.Where("tasks.group_name=?", filter.GroupName)
	}
	if filter.TagID > 0 {
		// 连上 task_tags 中间表，只留贴了指定标签的任务
		query = query.Joins("JOIN task_tags ON task_tags.task_id = tasks.id").
			Where("task_tags.tag_id = ?", filter.TagID)
	}

	// 3. 第 1 条 SQL：统计符合上述全部条件的总条数（注意必须在加分页 LIMIT 之前统计！）
	// Session(&gorm.Session{}) 的作用：把拼好的条件“复印一份干净副本”来跑 Count，
	// 防止 Count 内部生成的 SELECT count(*) 污染下面真正查列表的 query 对象
	var total int64
	if err := query.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 如果总数已经是 0，直接返回空切片，省去发第 2 条 SQL 的网络开销
	tasks := make([]model.Task, 0)
	if total == 0 {
		return tasks, 0, nil
	}

	// 4. 第 2 条 SQL：按优先级降序（高优先级在前）、ID 降序（新任务在前）排序并分页
	// Preload("Tags") 自动把查出来的这一页任务各自绑定的所有标签全部带出来
	offset := (filter.Page - 1) * filter.PageSize
	err := query.Session(&gorm.Session{}).
		Preload("Tags").
		Order("tasks.priority DESC, tasks.id DESC").
		Offset(offset).
		Limit(filter.PageSize).
		Find(&tasks).Error
	if err != nil {
		return nil, 0, err
	}

	return tasks, total, nil
}
