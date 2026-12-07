package config

import (
	"errors"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Listen        string
	Uploads       string
	Web           string
	Environment   string
	DemoLogin     bool   `yaml:"demo_login"`
	DSN           string `yaml:"-"`
	AppID         string `yaml:"-"`
	Secret        string `yaml:"-"`
	WXVersion     string `yaml:"-"`
	AdminPassword string `yaml:"-"`
}

// Load 从 YAML 读取监听地址和文件目录，从环境变量读取数据库连接和微信凭据。
// APP_ENV 可覆盖 YAML 中的环境；仅开发环境允许开启演示登录。
func Load(path string) (Config, error) {
	var c Config
	b, err := os.ReadFile(path)
	if err != nil {
		return c, err
	}
	if err = yaml.Unmarshal(b, &c); err != nil {
		return c, err
	}
	if e := os.Getenv("APP_ENV"); e != "" {
		c.Environment = e
	}
	c.DemoLogin = c.Environment == "development" && c.DemoLogin
	c.DSN = os.Getenv("MYSQL_DSN")
	c.AppID = os.Getenv("WX_APP_ID")
	c.Secret = os.Getenv("WX_APP_SECRET")
	c.WXVersion = os.Getenv("WX_ENV_VERSION")
	if c.WXVersion == "" {
		c.WXVersion = "trial"
	}
	c.AdminPassword = os.Getenv("SEED_ADMIN_PASSWORD")
	if c.Environment == "development" && c.AdminPassword == "" {
		c.AdminPassword = "GarageDemo2026!"
	}
	if c.DSN == "" || c.Listen == "" || c.Uploads == "" {
		return c, errors.New("请配置 MYSQL_DSN、listen 和 uploads")
	}
	if c.Environment != "development" && (c.AppID == "" || c.Secret == "" || len(c.AdminPassword) < 12 || c.AdminPassword == "GarageDemo2026!") {
		return c, errors.New("体验环境需要微信凭据和独立的 SEED_ADMIN_PASSWORD（至少 12 位）")
	}
	return c, nil
}
