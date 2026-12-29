package config

import (
	"fmt"
	"github.com/spf13/viper"
)

type Config struct {
	Server ServerConfig `mapstructure:"server"`
	MySQL  MySQLConfig  `mapstructure:"mysql"`
	JWT    JWTConfig    `mapstructure:"jwt"` //随JWTConfig结构体新增而增加
}

type ServerConfig struct {
	Port int    `mapstructure:"port"`
	Mode string `mapstructure:"mode"`
}

type MySQLConfig struct {
	Host            string `mapstructure:"host"`
	Port            int    `mapstructure:"port"`
	User            string `mapstructure:"user"`
	Password        string `mapstructure:"password"`
	DBName          string `mapstructure:"dbname"`
	MaxIdleConns    int    `mapstructure:"max_idle_conns"`
	MaxOpenConns    int    `mapstructure:"max_open_conns"`
	ConnMaxLifetime int    `mapstructure:"conn_max_lifetime"`
}

// 新增结构体：注意 mapstructure 标签必须和 yaml 里的字段名一模一样
type JWTConfig struct {
	Secret      string `mapstructure:"secret"`
	ExpireHours int    `mapstructure:"expire_hours"`
}

var GlobalConfig *Config

func InitConfig(path string) error {
	//指定要访问的文件位置
	viper.SetConfigFile(path)
	//读取文件并把读取的类容放到viper内部，如果文件不存在，返回err
	if err := viper.ReadInConfig(); err != nil {
		return fmt.Errorf("解析配置文件失败: %w", err)
	}
	var cfg Config
	//反序列化，把json写为结构体并存入cfg所指的地方，不加&，viper会把类容写到cfg的复印件上面
	if err := viper.Unmarshal(&cfg); err != nil {
		return fmt.Errorf("解析配置文件失败: %w", err)
	}
	//将填满的配置返回给全局的配置
	GlobalConfig = &cfg
	return nil
}
