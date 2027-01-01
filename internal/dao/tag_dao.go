package dao

import (
	"github.com/Zippylangking/taskhub/internal/model"
	"gorm.io/gorm"
)

type TagDAO struct {
	db *gorm.DB
}

func NewTagDAO(db *gorm.DB) *TagDAO {
	return &TagDAO{db: db}
}

// Create 插入一条新标签
func (d *TagDAO) Create(tag *model.Tag) error {
	return d.db.Create(tag).Error
}

// GetByUserAndName 查询“某个用户”名下有没有重名标签
// 原因：允许用户 A 和用户 B 各自建一个叫“工作”的标签，但同一个用户不能建两个“工作”
func (d *TagDAO) GetByUserAndName(userID uint, name string) (*model.Tag, error) {
	var tag model.Tag
	err := d.db.Where("user_id=? AND name=?", userID, name).First(&tag).Error
	if err != nil {
		return nil, err
	}
	return &tag, nil
}

// ListByUserID 查询某个用户的全部标签
// 返回值：切片 []model.Tag（列表）和 error
func (d *TagDAO) ListByUserID(userID uint) ([]model.Tag, error) {
	var tags []model.Tag
	// Find 用于查多条记录，Order("id ASC") 按创建时间/ID 从小到大排序
	err := d.db.Where("user_id=?", userID).Order("id ASC").Find(&tags).Error
	if err != nil {
		return nil, err
	}
	return tags, nil
}

// DeleteByIDAndUserID 根据标签 ID 和用户 ID 删除标签
// 返回值：(受影响的行数 int64, 错误 error)
func (d *TagDAO) DeleteByIDAndUserID(id, userID uint) (int64, error) {
	// 注意看条件：必须同时满足 id = ? AND user_id = ?
	result := d.db.Where("id=? AND user_id=?", id, userID).Delete(&model.Tag{})
	return result.RowsAffected, result.Error
	//在 MySQL 里，执行 DELETE FROM tags WHERE id = 999 AND user_id = 1 时，
	// 哪怕表里根本没有 ID=999 的行，MySQL 也不会报 SQL 错误，它只会平静地
	// 告诉你“本次删除了 0 行（RowsAffected == 0）”。
	//所以我们把 RowsAffected 返回给 Service 层：如果是 0，Service 就知道“要么这个标签根本不存在，
	// 要么它属于别人”，从而准确地给前端返回 404
}

// GetByIDsAndUserID 一次性查出属于当前用户、且 ID 在给定列表里的所有标签
// 生成 SQL: SELECT * FROM tags WHERE id IN (1, 2) AND user_id = 1
func (d *TagDAO) GetByIDAndUserID(ids []uint, userID uint) ([]model.Tag, error) {
	var tags []model.Tag
	// 注意：这里是查多个标签，所以用 Find，不用 First
	err := d.db.Where("id IN ? AND user_id=?", ids, userID).Find(&tags).Error
	if err != nil {
		return nil, err
	}
	return tags, nil
}
