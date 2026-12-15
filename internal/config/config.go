package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/viper"
)

// Config 是应用的全部配置。
type Config struct {
	App    AppConfig    `mapstructure:"app"`
	Server ServerConfig `mapstructure:"server"`
	Log    LogConfig    `mapstructure:"log"`
	MySQL  MySQLConfig  `mapstructure:"mysql"`
}

// AppConfig 是应用基础配置。
type AppConfig struct {
	Name string `mapstructure:"name"`
	Mode string `mapstructure:"mode"`
}

// ServerConfig 是 HTTP 服务配置。
type ServerConfig struct {
	Host string `mapstructure:"host"`
	Port int    `mapstructure:"port"`
}

// LogConfig 是日志配置。
type LogConfig struct {
	Level  string `mapstructure:"level"`
	Format string `mapstructure:"format"`
	Output string `mapstructure:"output"`
}

// MySQLConfig 是 MySQL 连接配置。
type MySQLConfig struct {
	Host            string        `mapstructure:"host"`
	Port            int           `mapstructure:"port"`
	User            string        `mapstructure:"user"`
	Password        string        `mapstructure:"password"`
	Database        string        `mapstructure:"database"`
	Params          string        `mapstructure:"params"`
	MaxOpenConns    int           `mapstructure:"max_open_conns"`
	MaxIdleConns    int           `mapstructure:"max_idle_conns"`
	ConnMaxLifetime time.Duration `mapstructure:"conn_max_lifetime"`
}

// DSN 根据 MySQL 配置拼装数据库连接字符串。
func (m MySQLConfig) DSN() string {
	// 拼接基础连接参数，开启 utf8mb4、自动解析时间与本地时区。
	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		m.User, m.Password, m.Host, m.Port, m.Database,
	)
	// 追加额外连接参数，去掉可能多余的前导 &。
	if m.Params != "" {
		dsn += "&" + strings.TrimPrefix(m.Params, "&")
	}
	return dsn
}

// Load 加载配置文件，环境变量以 AUTH_PLATFORM_ 为前缀并覆盖配置（如 AUTH_PLATFORM_SERVER_PORT）。
func Load(path string) (*Config, error) {
	// 创建独立的 viper 实例。
	v := viper.New()

	// 指定配置文件路径；未指定时按默认路径查找 configs/config.yaml。
	if path != "" {
		v.SetConfigFile(path)
	} else {
		v.SetConfigName("config")
		v.SetConfigType("yaml")
		v.AddConfigPath("./configs")
		v.AddConfigPath(".")
	}

	// 开启环境变量覆盖：前缀 AUTH_PLATFORM_，并将配置键中的点替换为下划线。
	v.SetEnvPrefix("AUTH_PLATFORM")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	// 设置默认值，保证配置文件缺省时也能正常运行。
	v.SetDefault("app.name", "auth-platform")
	v.SetDefault("app.mode", "debug")
	v.SetDefault("server.host", "0.0.0.0")
	v.SetDefault("server.port", 8080)
	v.SetDefault("log.level", "info")
	v.SetDefault("log.format", "console")
	v.SetDefault("log.output", "stdout")
	v.SetDefault("mysql.host", "127.0.0.1")
	v.SetDefault("mysql.port", 3306)
	v.SetDefault("mysql.user", "root")
	v.SetDefault("mysql.password", "")
	v.SetDefault("mysql.database", "auth_platform")
	v.SetDefault("mysql.params", "")
	v.SetDefault("mysql.max_open_conns", 50)
	v.SetDefault("mysql.max_idle_conns", 10)
	v.SetDefault("mysql.conn_max_lifetime", time.Hour)

	// 读取配置文件，文件不存在时忽略并使用默认值，其他错误则返回。
	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("read config: %w", err)
		}
	}

	// 将配置反序列化到结构体。
	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}
	return &cfg, nil
}
