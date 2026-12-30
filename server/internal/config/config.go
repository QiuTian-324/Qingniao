package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server ServerConfig `yaml:"server"`
	MySQL  MySQLConfig  `yaml:"mysql"`
	Redis  RedisConfig  `yaml:"redis"`
	JWT    JWTConfig    `yaml:"jwt"`
	Log    LogConfig    `yaml:"log"`
	AI     AIConfig     `yaml:"ai"`
}

// AIConfig 智谱 BigModel（open.bigmodel.cn）大模型接入配置。apiKey 为空时 AI 模块整体不可用。
type AIConfig struct {
	BaseURL      string        `yaml:"baseUrl"`
	APIKey       string        `yaml:"apiKey"`
	DefaultModel string        `yaml:"defaultModel"`
	Timeout      time.Duration `yaml:"timeout"`
	MaxTokens    int           `yaml:"maxTokens"`
	HistoryLimit int           `yaml:"historyLimit"`
}

type ServerConfig struct {
	Addr         string        `yaml:"addr"`
	Mode         string        `yaml:"mode"`
	ReadTimeout  time.Duration `yaml:"readTimeout"`
	WriteTimeout time.Duration `yaml:"writeTimeout"`
	AllowOrigins []string      `yaml:"allowOrigins"`
}

type MySQLConfig struct {
	DSN             string        `yaml:"dsn"`
	MaxIdleConns    int           `yaml:"maxIdleConns"`
	MaxOpenConns    int           `yaml:"maxOpenConns"`
	ConnMaxLifetime time.Duration `yaml:"connMaxLifetime"`
	AutoMigrate     bool          `yaml:"autoMigrate"`
	LogLevel        string        `yaml:"logLevel"`
}

type RedisConfig struct {
	Addr     string `yaml:"addr"`
	Password string `yaml:"password"`
	DB       int    `yaml:"db"`
	PoolSize int    `yaml:"poolSize"`
}

type JWTConfig struct {
	Secret        string        `yaml:"secret"`
	AccessExpire  time.Duration `yaml:"accessExpire"`
	RefreshExpire time.Duration `yaml:"refreshExpire"`
	Issuer        string        `yaml:"issuer"`
}

type LogConfig struct {
	Level  string `yaml:"level"`
	Format string `yaml:"format"`
}

// Load 读取 yaml 配置，并用 IM_ 前缀环境变量覆盖关键项，便于容器化部署。
func Load(path string) (*Config, error) {
	cfg := &Config{}

	raw, err := os.ReadFile(path)
	if err != nil {
		if !os.IsNotExist(err) {
			return nil, fmt.Errorf("read config %s: %w", path, err)
		}
		// 配置文件缺失时使用内置默认值，方便快速启动
		cfg.applyDefaults()
	} else {
		if err := yaml.Unmarshal(raw, cfg); err != nil {
			return nil, fmt.Errorf("parse config %s: %w", path, err)
		}
		cfg.applyDefaults()
	}

	cfg.applyEnv()
	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (c *Config) applyDefaults() {
	if c.Server.Addr == "" {
		c.Server.Addr = "0.0.0.0:8080"
	}
	if c.Server.Mode == "" {
		c.Server.Mode = "debug"
	}
	if c.Server.ReadTimeout == 0 {
		c.Server.ReadTimeout = 15 * time.Second
	}
	if c.Server.WriteTimeout == 0 {
		c.Server.WriteTimeout = 15 * time.Second
	}
	if len(c.Server.AllowOrigins) == 0 {
		c.Server.AllowOrigins = []string{
			"http://localhost:5173",
			"http://localhost:34115",
			"http://wails.localhost",
			"wails://wails",
		}
	}
	if c.MySQL.MaxIdleConns == 0 {
		c.MySQL.MaxIdleConns = 10
	}
	if c.MySQL.MaxOpenConns == 0 {
		c.MySQL.MaxOpenConns = 100
	}
	if c.MySQL.ConnMaxLifetime == 0 {
		c.MySQL.ConnMaxLifetime = time.Hour
	}
	if c.MySQL.LogLevel == "" {
		c.MySQL.LogLevel = "warn"
	}
	if c.Redis.PoolSize == 0 {
		c.Redis.PoolSize = 50
	}
	if c.JWT.Secret == "" {
		c.JWT.Secret = "dev-only-secret-change-me-in-production"
	}
	if c.JWT.AccessExpire == 0 {
		c.JWT.AccessExpire = 2 * time.Hour
	}
	if c.JWT.RefreshExpire == 0 {
		c.JWT.RefreshExpire = 168 * time.Hour
	}
	if c.JWT.Issuer == "" {
		c.JWT.Issuer = "im-office"
	}
	if c.Log.Level == "" {
		c.Log.Level = "debug"
	}
	if c.Log.Format == "" {
		c.Log.Format = "text"
	}
	if c.AI.BaseURL == "" {
		c.AI.BaseURL = "https://open.bigmodel.cn/api/paas/v4"
	}
	if c.AI.DefaultModel == "" {
		c.AI.DefaultModel = "glm-4.5-flash"
	}
	if c.AI.Timeout == 0 {
		c.AI.Timeout = 120 * time.Second
	}
	if c.AI.MaxTokens == 0 {
		c.AI.MaxTokens = 4096
	}
	if c.AI.HistoryLimit == 0 {
		c.AI.HistoryLimit = 20
	}
}

func (c *Config) applyEnv() {
	if v := os.Getenv("IM_SERVER_ADDR"); v != "" {
		c.Server.Addr = v
	}
	if v := os.Getenv("IM_SERVER_MODE"); v != "" {
		c.Server.Mode = v
	}
	if v := os.Getenv("IM_MYSQL_DSN"); v != "" {
		c.MySQL.DSN = v
	}
	if v := os.Getenv("IM_REDIS_ADDR"); v != "" {
		c.Redis.Addr = v
	}
	if v := os.Getenv("IM_REDIS_PASSWORD"); v != "" {
		c.Redis.Password = v
	}
	if v := os.Getenv("IM_REDIS_DB"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			c.Redis.DB = n
		}
	}
	if v := os.Getenv("IM_JWT_SECRET"); v != "" {
		c.JWT.Secret = v
	}
	if v := os.Getenv("IM_LOG_LEVEL"); v != "" {
		c.Log.Level = v
	}
	if v := os.Getenv("IM_AI_API_KEY"); v != "" {
		c.AI.APIKey = v
	}
	if v := os.Getenv("IM_AI_BASE_URL"); v != "" {
		c.AI.BaseURL = v
	}
	if v := os.Getenv("IM_AI_MODEL"); v != "" {
		c.AI.DefaultModel = v
	}
}

func (c *Config) validate() error {
	if c.MySQL.DSN == "" {
		return fmt.Errorf("mysql dsn 不能为空（可在 config.yaml 或 IM_MYSQL_DSN 中配置）")
	}
	if strings.TrimSpace(c.Redis.Addr) == "" {
		return fmt.Errorf("redis addr 不能为空")
	}
	if c.Server.Mode != "debug" && len(c.JWT.Secret) < 32 {
		return fmt.Errorf("生产模式下 JWT secret 长度必须 >= 32")
	}
	return nil
}
