package dao

import (
	"github.com/Zippylangking/taskhub/internal/model"
	"gorm.io/gorm"
)

//注册业务需要数据库干 3 件事：按用户名查人、按邮箱查人、把新用户插进表里。

// UserDAO 专门负责 users 表的数据库操作
type UserDAO struct {
	db *gorm.DB // 持有数据库连接，不直接硬编码全局变量，方便以后做单元测试和事务扩展，一个连接上数据库的遥控器
}

// NewUserDAO 构造函数：把数据库连接传进来，造出一个 UserDAO 实例
func NewUserDAO(db *gorm.DB) *UserDAO {
	return &UserDAO{db: db}
}

// Create 往 users 表插入一条新记录
// 注意参数是指针 *model.User：插入成功后，GORM 会自动把 MySQL 生成的自增 ID 回填进这个结构体里
func (d *UserDAO) Create(user *model.User) error {
	//model.User转小写，gorm可以猜出是user表。
	return d.db.Create(user).Error
}

// GetByUsername 按用户名查询单个用户
// 返回值：查到了返回 (*model.User, nil)；没查到或出错返回 (nil, err)
func (d *UserDAO) GetByUsername(username string) (*model.User, error) {
	var user model.User

	// 等价于 SQL: SELECT * FROM users WHERE username = ? AND deleted_at IS NULL LIMIT 1
	// 使用 ? 占位符是为了防止 SQL 注入攻击
	err := d.db.Where("username=?", username).First(&user).Error

	if err != nil {
		return nil, err
	}
	return &user, nil

}

// GetByEmail 按邮箱查询单个用户
func (d *UserDAO) GetByEmail(email string) (*model.User, error) {
	var user model.User

	err := d.db.Where("email=?", email).First(&user).Error

	if err != nil {
		return nil, err
	}
	return &user, nil
}
