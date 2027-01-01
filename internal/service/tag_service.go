package service

import (
	"errors"

	"github.com/Zippylangking/taskhub/internal/dao"
	"github.com/Zippylangking/taskhub/internal/model"
	"gorm.io/gorm"
)

var (
	ErrTagExists   = errors.New("该标签已存在")
	ErrTagNotFound = errors.New("标签不存在或无权操作")
)

type TagService struct {
	tagDAO *dao.TagDAO
}

func NewTagService(tagDAO *dao.TagDAO) *TagService {
	return &TagService{tagDAO: tagDAO}
}

// CreateTag 创建标签
func (s *TagService) CreateTag(userID uint, name string, color string) (*model.Tag, error) {
	// 1. 先检查当前用户名下是否已有同名标签（和注册查重完全一样的逻辑）
	_, err := s.tagDAO.GetByUserAndName(userID, name)
	if err == nil {
		return nil, ErrTagExists
	}
	//is会返回两个错误是否相同，不相同返回false。当错误不上没查到，直接把错误往上抛
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	// 2. 如果前端没传颜色，由后端补一个默认蓝色
	// 原因：Go 里字符串默认值是 ""，直接传 "" 给 GORM 可能会覆盖掉数据库表的 default:'#3B82F6'
	if color == "" {
		color = "#f791c5"
	}

	// 3. 组装结构体并落库
	tag := &model.Tag{
		UserID: userID,
		Name:   name,
		Color:  color,
	}

	if err = s.tagDAO.Create(tag); err != nil {
		return nil, err
	}

	return tag, nil

}

// ListTags 获取当前用户的全部标签
func (s *TagService) ListTags(userID uint) ([]model.Tag, error) {
	return s.tagDAO.ListByUserID(userID)
}

// DeleteTag 删除当前用户的指定标签
func (s *TagService) DeleteTag(userID, tagID uint) error {
	rowsAffected, err := s.tagDAO.DeleteByIDAndUserID(tagID, userID)
	if err != nil {
		return err
	}
	// 受影响行数为 0，说明没删掉任何东西 -> 标签不存在或者属于别的用户
	if rowsAffected == 0 {
		return ErrTagNotFound
	}
	return nil
}
