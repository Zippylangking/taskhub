package service

import (
	"errors"

	"github.com/Zippylangking/taskhub/config"
	"github.com/Zippylangking/taskhub/internal/dao"
	"github.com/Zippylangking/taskhub/internal/model"
	"github.com/Zippylangking/taskhub/pkg/utils"
	"gorm.io/gorm"
)

/* Service 层：编排注册的业务规则（internal/service/user_service.go）
想一下“注册”这件事真正的逻辑步骤：

查用户名是不是已经被别人抢注了？（如果是，拒绝）

查邮箱是不是已经被别人注册了？（如果是，拒绝）

用第 3.3 步写的 utils.HashPassword 把明文密码加密成乱码。

拼出一个 model.User 结构体，交给 DAO 存入 MySQL。 */

var (
	ErrUsernameExists     = errors.New("用户名已被占用")
	ErrEmailExists        = errors.New("邮箱已被注册")
	ErrInvalidCredentials = errors.New("用户名或密码错误")
)

type UserService struct {
	userDAO *dao.UserDAO     // Service 依赖 DAO 来读写数据库
	jwtCfg  config.JWTConfig //持有 JWT 配置（密钥和过期时间）
}

func NewUserService(userDAO *dao.UserDAO, jwtCfg config.JWTConfig) *UserService {
	return &UserService{
		userDAO: userDAO,
		jwtCfg:  jwtCfg,
	}
}

// Register 处理用户注册的核心业务
// 注意看参数和返回值：全是纯 Go 类型，没有任何 gin.Context！
func (s *UserService) Register(username, email, password string) (*model.User, error) {
	// 1. 检查用户名是否已存在
	_, err := s.userDAO.GetByUsername(username)
	if err == nil {
		// err == nil 说明在数据库里查到了这个人 -> 名字被占用了！
		return nil, ErrUsernameExists
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		// 如果错误不是“没查到”，说明是 MySQL 断连等真故障，直接把错误往上
		return nil, err
	}

	// 2. 检查邮箱是否已存在（逻辑同上
	_, err = s.userDAO.GetByEmail(email)
	if err == nil {
		return nil, ErrEmailExists
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	// 3. 把明文密码用 bcrypt 加密（严禁存明文）
	hashedPassword, err := utils.HashPassword(password)

	if err != nil {
		return nil, err
	}

	// 4. 组装用户对象并写入数据库
	user := &model.User{
		Username:     username,
		Email:        email,
		PasswordHash: hashedPassword,
	}
	if err = s.userDAO.Create(user); err != nil {
		return nil, err
	}

	// 此时 user.ID 已经被 GORM 自动填上了数据库生成的真实主键，直接返回
	return user, nil
}

// Login 处理用户登录核心业务
// 参数：明文用户名、明文密码
// 返回值：签发好的 JWT 字符串、用户对象、错误
func (s *UserService) Login(username, password string) (string, *model.User, error) {
	// 1. 去数据库按用户名查人
	user, err := s.userDAO.GetByUsername(username)
	if err != nil {
		// 如果错误是“查无此人”，转换成统一的“用户名或密码错误”返回
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", nil, ErrInvalidCredentials
		}
		// 如果是数据库断连等真故障，原样把错误往上抛
		return "", nil, err
	}

	// 2. 用第 3.3 步写的 bcrypt 工具比对密码
	// user.PasswordHash 是数据库里存的乱码密文，password 是用户刚输入的明文
	if !utils.CheckPassword(user.PasswordHash, password) {
		return "", nil, ErrInvalidCredentials
	}

	// 3. 账号密码都对了！用服务器密钥签发一张 JWT 门票
	token, err := utils.GenerateToken(user.ID, user.Username, s.jwtCfg.Secret, s.jwtCfg.ExpireHours)
	if err != nil {
		return "", nil, err
	}
	return token, user, nil
}
