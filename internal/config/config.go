package config

import (
	"errors"
	"io"
	"net"
	"net/url"
	"os"

	driver "github.com/go-sql-driver/mysql"
	"gopkg.in/yaml.v3"
)

type Config struct {
	JWTSecret  string `yaml:"-"`
	Listen     string `yaml:"listen"`
	CORSOrigin string `yaml:"cors_origin"`
	MySQL      MySQL  `yaml:"mysql"`
	Redis      Redis  `yaml:"redis"`
	Log        Log    `yaml:"slog"`
}

type MySQL struct {
	Address  string `yaml:"address"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	Database string `yaml:"database"`
	GORM     GORM   `yaml:"gorm"`
}

type GORM struct {
	TablePrefix string `yaml:"table_prefix"`
}

// DSN 使用驱动生成连接串，避免数据库名中的特殊字符改变连接参数。
func (m MySQL) DSN() string {
	c := driver.NewConfig()
	c.Net, c.Addr, c.User, c.Passwd, c.DBName = "tcp", m.Address, m.User, m.Password, m.Database
	c.Params = map[string]string{"charset": "utf8mb4"}
	return c.FormatDSN()
}

type Redis struct {
	Address  string `yaml:"address"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	DB       int    `yaml:"db"`
}

type Log struct {
	Dir string `yaml:"dir"`
}

// Load 读取并校验一份独立的配置快照。错误消息避免回显 YAML 中的凭据。
func Load(path string) (Config, error) {
	c := Config{
		Log: Log{Dir: "runtime/slog"},
	}
	f, err := os.Open(path)
	if err != nil {
		return c, err
	}
	defer f.Close()

	// 解码 YAML 配置
	d := yaml.NewDecoder(f)
	// 禁止解码未知字段
	d.KnownFields(true)
	if err := d.Decode(&c); err != nil {
		return c, errors.New("YAML 配置格式或字段有误")
	}
	if err := d.Decode(new(any)); err != io.EOF {
		return c, errors.New("配置文件只允许一个 YAML 文档")
	}
	if c.Listen == "" || c.Log.Dir == "" || c.MySQL.User == "" || c.MySQL.Database == "" {
		return c, errors.New("请配置 listen、slog.dir、mysql.user 和 mysql.database")
	}
	if _, _, err := net.SplitHostPort(c.MySQL.Address); err != nil {
		return c, errors.New("mysql.address 需要主机和端口")
	}
	if c.CORSOrigin != "" {
		origin, err := url.Parse(c.CORSOrigin)
		if err != nil || (origin.Scheme != "http" && origin.Scheme != "https") || origin.Host == "" || origin.Scheme+"://"+origin.Host != c.CORSOrigin {
			return c, errors.New("cors_origin 需要完整的 HTTP 或 HTTPS 来源，例如 http://localhost:5173")
		}
	}
	if c.Redis.Address == "" {
		return c, errors.New("请配置 redis.address")
	}
	if _, _, err := net.SplitHostPort(c.Redis.Address); err != nil {
		return c, errors.New("redis.address 需要主机和端口")
	}
	if c.Redis.DB < 0 {
		return c, errors.New("redis.db 必须为非负整数")
	}
	// 只有显式提供共享密钥才装配受保护的基础接口。
	c.JWTSecret = os.Getenv("G6R_JWT_SECRET")
	if c.JWTSecret != "" && len(c.JWTSecret) < 32 {
		return c, errors.New("G6R_JWT_SECRET 至少需要 32 字节")
	}
	return c, nil
}
