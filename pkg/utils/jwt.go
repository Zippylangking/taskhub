package utils

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// CustomClaims 定义要往 JWT 门票里塞哪些信息
type CustomClaims struct {
	UserID   uint   `json:"user_id"`
	Username string `json:"username"`

	// 结构体嵌入（Go 里类似继承的写法）：go允许直接嵌套一个结构体，这样能直接拥有它内部的字段和实现字段的方法
	// 自动拥有过期时间(ExpiresAt)、签发时间(IssuedAt)、签发人(Issuer)等标准字段
	jwt.RegisteredClaims
}

// GenerateToken 登录成功后调用：生成一张带签名的 JWT 字符串
// 参数：userID、username 要写进票里的信息；secret 服务器密钥；expireHours 有效小时数
// 返回值：生成的 Token 字符串；error
func GenerateToken(userID uint, username string, secret string, expireHours int) (string, error) {
	now := time.Now()
	// 1. 填好门票上的所有内容
	claims := CustomClaims{
		UserID:   userID,
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			// 过期时间 = 当前时间 + expireHours 小时
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Duration(expireHours) * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(now), // 签发时间
			Issuer:    "taskhub",               // 签发者
		},
	}

	// 2. 选择 HS256 对称签名算法，把信息打包成未签名的 Token 对象
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// 3. 用服务器密钥盖上防伪章，得到最终字符串（注意密钥也要转成 []byte）
	return token.SignedString([]byte(secret))
}

// ParseToken 收到受保护接口请求时调用：验票并还原出里面的 CustomClaims
// 参数：tokenString 前端传来的 Token 字符串；secret 服务器密钥
// 返回值：解析出的用户信息结构体指针 *CustomClaims；error
func ParseToken(tokenstring string, secret string) (*CustomClaims, error) {
	// 1. 准备一个空的 CustomClaims 容器，等下让 jwt 库把解出来的数据填进去
	claims := &CustomClaims{}

	// 2. ParseWithClaims 会一边解开 Token，一边调用我们传进去的回调函数索要密钥
	token, err := jwt.ParseWithClaims(tokenstring, claims, func(token *jwt.Token) (any, error) {
		// 安全检查：确认对方用的是我们预期的 HMAC 算法，防止算法替换攻击
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("非法的签名算法")
		}
		// 把密钥交给 jwt 库去核对防伪签名
		return []byte(secret), nil
	})

	if err != nil {
		return nil, err
	}

	// 3. 确认签名无误且未过期
	if !token.Valid {
		return nil, errors.New("无效的 token")
	}

	return claims, nil
}

/* 1. 为什么不直接把 secret 传给 ParseWithClaims，非要传个函数？
一张完整的 JWT 字符串由英文句号 . 切成三段：头部(Header).载荷(Payload).防伪签名(Signature)。

头部里写着这张票是用什么算法签名的（比如 HS256）。

载荷里装着你的 CustomClaims（user_id、username、过期时间）。

防伪签名是用服务器密钥 secret 算出来的防伪印章。

如果直接把 secret 传进去，代码就没机会先检查“对方到底用了什么算法”。所以 jwt 库把验票拆成了“你问我答”的接力流程：

jwt.ParseWithClaims 先把 tokenString 的第一段（头部）拆开，读出它声称使用的算法，装进一个临时 token 对象里。

此时库暂停下来，把刚拆出来的 token 递给你传进去的回调函数，问你两件事：“它说自己用的是这个算法，你认不认？如果认，请把用来验章的密钥给我！”

你的回调函数做完检查，把 []byte(secret) 返回给 jwt 库。

jwt 库拿到你给的密钥，继续完成最后一步：核对防伪签名对不对、检查过期时间到了没。

2. 回调函数里最怪的那一行：if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok
这行用的是 Go 语言的类型断言（Type Assertion）语法：接口变量.(具体类型)，用来“验明正身”。

token.Method 的类型是一个通用接口（可以是 HMAC 对称算法、RSA 非对称算法，甚至是 none 无签名算法）。

token.Method.(*jwt.SigningMethodHMAC) 的意思是：判断 token.Method 底层到底是不是 HMAC 这类算法（HS256 就属于 *jwt.SigningMethodHMAC）。

它会返回两个值：转换后的结果和布尔值 ok（true 表示匹配，false 表示不是）。因为我们只需要知道“是不是”，用不到转换后的具体值，所以用下划线 _ 把第一个返回值扔掉。

为什么要多此一举查算法？ 防算法替换攻击。
如果黑客把 Token 头部偷偷改成 alg: none（不验签）或者改成其他算法，
没有这行拦截就可能绕过校验；有了它，只要不是预期的 HMAC 算法，回调函数直接返回 error，验票立刻失败。

*/
