package service

import (
	"errors"
	"time"

	"github.com/Zippylangking/taskhub/internal/dao"
	"github.com/Zippylangking/taskhub/internal/model"
	"gorm.io/gorm"
)

var (
	ErrTaskNotFound = errors.New("任务不存在或无权访问")
	ErrInvalidTags  = errors.New("包含不存在或无权使用的标签")
)

// CreateTaskInput 定义 Service 层接收的创建任务参数包
// 原因：参数有 6 个，全写在函数括号里太长且容易传错顺序，打包成一个结构体最清晰
type CreateTaskInput struct {
	Title       string
	Description string
	GroupName   string
	Priority    int8
	DueDate     *time.Time
	TagIDs      []uint
}

// UpdateTaskInput 局部更新任务的参数包（全用指针，nil 表示“本次不修改该字段”）
type UpdateTaskInput struct {
	Title       *string
	Description *string
	GroupName   *string
	Priority    *int8
	DueDate     *time.Time
	TagIDs      *[]uint
}

// ListTasksInput Service 层接收的列表查询条件
type ListTasksInput struct {
	Status    *int8
	GroupName string
	TagID     uint
	Page      int
	PageSize  int
}

// ListTasksResult 统一的分页返回结构（包含当前页数据 + 分页元信息）
type ListTasksResult struct {
	List     []model.Task `json:"list"`
	Total    int64        `json:"total"`
	Page     int          `json:"page"`
	PageSize int          `json:"page_size"`
}

type TaskService struct {
	taskDAO *dao.TaskDAO //要找 taskDAO 落库
	tagDAO  *dao.TagDAO  // 需要用它来校验前端传来的 tag_ids 是否合法
}

func NewTaskService(taskDAO *dao.TaskDAO, tagDAO *dao.TagDAO) *TaskService {
	return &TaskService{
		taskDAO: taskDAO,
		tagDAO:  tagDAO}
}

// CreateTask 创建任务并绑定标签
func (s *TaskService) CreateTask(userID uint, input CreateTaskInput) (*model.Task, error) {
	// 1. 补齐默认值：如果前端没传分组或优先级，由后端兜底
	if input.GroupName == "" {
		input.GroupName = "默认分组"
	}
	if input.Priority == 0 {
		input.Priority = 1 // 默认低优先级
	}

	// 2. 如果前端传了标签 ID，先去重并校验这些标签是不是全属于当前用户
	var tags []model.Tag

	if len(input.TagIDs) > 0 {
		// 先用 map 去掉前端可能误传的重复 ID（比如 [1, 1] -> [1]）
		uniqueIDs := dedupUintSlice(input.TagIDs)

		foundTags, err := s.tagDAO.GetByIDAndUserID(uniqueIDs, userID)
		if err != nil {
			return nil, err
		}

		// 因果判断：假设去重后要绑定 2 个标签，但数据库只查出来 1 个
		// 说明另 1 个标签要么根本不存在，要么是别人建的 -> 立刻拒绝！
		if len(uniqueIDs) != len(foundTags) {
			return nil, ErrInvalidTags
		}
		tags = foundTags
	}

	// 3. 组装任务对象（新创建的任务状态固定从“待办”开始）
	task := &model.Task{
		UserID:      userID,
		Title:       input.Title,
		Description: input.Description,
		GroupName:   input.GroupName,
		Status:      model.TaskStatusTodo,
		Priority:    input.Priority,
		DueDate:     input.DueDate,
		Tags:        tags, // 把校验通过的标签挂到任务上，交给 GORM 写中间表}
	}

	if err := s.taskDAO.Create(task); err != nil {
		return nil, err
	}
	return task, nil
}

// GetTask 获取单条任务详情
func (s *TaskService) GetTask(userID, taskID uint) (*model.Task, error) {
	task, err := s.taskDAO.GetByIDAndUserID(taskID, userID)
	if err != nil {
		// 这里用的是 First，查不到时会返回 gorm.ErrRecordNotFound，我们转成友好的业务错误
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrTaskNotFound
		}
		return nil, err
	}
	return task, nil
}

// dedupUintSlice 辅助小函数：对 uint 切片去重（熟悉的 map 去重）
func dedupUintSlice(ids []uint) []uint {
	seen := make(map[uint]bool, len(ids))
	result := make([]uint, 0, len(ids))
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			result = append(result, id)
		}
	}
	return result
}

// UpdateTask 更新当前用户的指定任务

/*
	局部更新（Partial Update）。

假设任务 1 原来叫 "写简历"，优先级是 3（高），贴着标签 [1, 2]。
现在用户只想改个标题，于是前端只发过来：{"title": "写后端简历"}，没传 priority 也没传 tag_ids。

如果 UpdateTaskInput 里用普通类型 Priority int8：前端没传时，Go 会默认填 0，你根本分不清“用户压
根没想改优先级”还是“用户想把优先级改成 0”。

用指针（*string、*int8、*[]uint）就完美区分开了：
前端没传这个字段 → 指针是 nil → 保持数据库原值不动！

前端传了这个字段 → 指针非 nil → 用 *指针 取出新值覆盖上去！

尤其是 TagIDs *[]uint：没传就是 nil（不改标签）；传了 "tag_ids": []
就是非 nil 的空切片（清空全部标签）
*/
func (s *TaskService) UpdateTask(id, userID uint, input UpdateTaskInput) (*model.Task, error) {
	// 1. 先查出原任务（顺便完成了“任务是否存在 + 是否属于当前用户”的双重校验）
	task, err := s.taskDAO.GetByIDAndUserID(id, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrTaskNotFound
		}
		return nil, err
	}

	// 2. 因果顺序很重要：在真正写数据库之前，先把新标签合法性验完！
	// 如果先改了标题、再验标签发现标签非法报错，数据库里的标题就已经被改脏了
	var newTags []model.Tag
	if input.TagIDs != nil {
		// 初始化成空切片（非 nil），保证清空标签后返回给前端的是 [] 而不是 null
		newTags = make([]model.Tag, 0)
		if len(*input.TagIDs) > 0 {
			uniqueIDs := dedupUintSlice(*input.TagIDs)

			foundTags, err := s.tagDAO.GetByIDAndUserID(uniqueIDs, userID)
			if err != nil {
				return nil, err
			}
			if len(foundTags) != len(uniqueIDs) {
				return nil, ErrInvalidTags
			}
			newTags = foundTags
		}
	}
	// 3. 把前端传过来的非 nil 字段，逐个覆盖到刚查出来的 task 结构体上
	if input.Title != nil && *input.Title != "" {
		task.Title = *input.Title
	}
	if input.Description != nil {
		task.Description = *input.Description
	}
	if input.GroupName != nil && *input.GroupName != "" {
		task.GroupName = *input.GroupName
	}
	if input.Priority != nil {
		task.Priority = *input.Priority
	}
	if input.DueDate != nil {
		task.DueDate = input.DueDate
	}

	// 4. 先更新 tasks 主表
	if err := s.taskDAO.Update(task); err != nil {
		return nil, err
	}

	// 5. 如果前端传了 tag_ids，再更新 task_tags 中间表，并同步更新内存里的 task.Tags 口袋
	if input.TagIDs != nil {
		if err := s.taskDAO.ReplaceTags(task, newTags); err != nil {
			return nil, err
		}
		task.Tags = newTags
	}
	return task, nil
}

// DeleteTask 软删除当前用户的指定任务
func (s *TaskService) DeleteTask(userID, taskID uint) error {
	rowsAffected, err := s.taskDAO.DeleteByIDAndUserID(taskID, userID)
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrTaskNotFound
	}
	return nil
}

// ListTasks 查询当前用户的任务列表
func (s *TaskService) ListTasks(userID uint, input ListTasksInput) (*ListTasksResult, error) {
	// 分页参数兜底与防刷保护
	page := input.Page
	if page <= 0 {
		page = 1 // 没传或传了负数，默认看第 1 页
	}
	pageSize := input.PageSize
	if input.PageSize <= 0 {
		pageSize = 10 // 没传默认每页 10 条
	} else if input.PageSize > 50 {
		pageSize = 50 // 最高只允许一次查 50 条，防止恶意一次拉取全库拖垮服务器
	}

	tasks, total, err := s.taskDAO.List(dao.TaskListFilter{
		UserID:    userID,
		Status:    input.Status,
		GroupName: input.GroupName,
		TagID:     input.TagID,
		Page:      page,
		PageSize:  pageSize,
	})
	if err != nil {
		return nil, err
	}
	return &ListTasksResult{
		List:     tasks,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}
