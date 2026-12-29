package utils

import (
	"fmt"
	"testing"
)

func TestPasswordAndJWT(t *testing.T) {
	// === 实验 1：测试 bcrypt 加密与加盐 ===
	hash1, err := HashPassword("123456")
	if err != nil {
		t.Fatalf("加密失败: %v", err)
	}
	hash2, _ := HashPassword("123456")

	fmt.Println("第一次加密结果:", hash1)
	fmt.Println("第二次加密结果:", hash2) // 注意看：两次结果完全不一样！
	fmt.Println("输入正确密码比对:", CheckPassword(hash1, "123456"))
	fmt.Println("输入错误密码比对:", CheckPassword(hash1, "654321"))

	// === 实验 2：测试 JWT 生成与解析 ===
	secret := "my-test-secret-key"
	token, err := GenerateToken(1001, "agustin", secret, 24)
	if err != nil {
		t.Fatalf("生成 Token 失败: %v", err)
	}
	fmt.Println("\n生成的 JWT:", token)

	// 用正确的密钥解析
	claims, err := ParseToken(token, secret)
	if err != nil {
		t.Fatalf("解析 Token 失败: %v", err)
	}
	fmt.Printf("解析成功！UserID=%d, Username=%s, 过期时间=%v\n",
		claims.UserID, claims.Username, claims.ExpiresAt.Time,
	)

	// 故意用错误的密钥（或篡改后的 Token）解析，看会不会拦截
	_, err = ParseToken(token+"abc", secret)
	fmt.Println("篡改 Token 后的校验结果:", err)
}
