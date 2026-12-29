package utils

import (
	"golang.org/x/crypto/bcrypt"
)

// HashPassword 将明文密码加密成 bcrypt 哈希字符串
// 参数：password 用户输入的明文（如 "123456"）
// 返回值：加密后的乱码字符串；如果加密出错则返回 error
func HashPassword(password string) (string, error) {
	// GenerateFromPassword 接收的第一个参数必须是字节切片 []byte，所以用 []byte(password) 转换
	// 第二个参数 bcrypt.DefaultCost 是加密计算强度（默认 10，数值越大越安全但也越耗时）
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	// 把返回的 []byte 转回 string，方便存进 MySQL 的 varchar 字段
	return string(bytes), nil
}

// CheckPassword 校验用户输入的明文密码，和数据库存的密文是否匹配
// 参数：hashedPassword 数据库查出来的密文；password 用户登录时输入的明文
// 返回值：true 表示密码正确，false 表示密码错误
func CheckPassword(hashedPassword, password string) bool {
	// CompareHashAndPassword 内部会自动从密文里提取“盐”，再和明文做比对
	// 返回值为 nil 表示完全匹配；非 nil 表示不匹配
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	return err == nil
}
