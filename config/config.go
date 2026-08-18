package config

import (
	"fmt"
	"os"
	"strings"
)

type Config struct {
	Dir    string
	Addr   string
	Web    string
	Limit  int
	MaxTry int
}

func FromEnv(base Config) Config {
	p := envPrefix()
	if v := os.Getenv(p + "_DIR"); v != "" {
		base.Dir = v
	}
	if v := os.Getenv(p + "_ADDR"); v != "" {
		base.Addr = v
	}
	if v := os.Getenv(p + "_WEB"); v != "" {
		base.Web = v
	}
	if v := os.Getenv(p + "_LIMIT"); v != "" {
		base.Limit = parseInt(v)
	}
	if v := os.Getenv(p + "_MAXTRY"); v != "" {
		base.MaxTry = parseInt(v)
	}
	return base
}

func Normalize(c Config) (Config, error) {
	if strings.TrimSpace(c.Dir) == "" {
		c.Dir = "data"
	}
	if strings.TrimSpace(c.Addr) == "" {
		c.Addr = ":8080"
	}
	if strings.TrimSpace(c.Web) == "" {
		c.Web = "web"
	}
	if c.Limit <= 0 {
		c.Limit = 4096
	}
	if c.MaxTry <= 0 {
		c.MaxTry = 5
	}
	if c.MaxTry > 32 {
		c.MaxTry = 32
	}
	if !strings.Contains(c.Addr, ":") {
		return c, fmt.Errorf("addr must include port")
	}
	if strings.ContainsAny(c.Dir, "\x00") {
		return c, fmt.Errorf("dir must not contain NUL")
	}
	return c, nil
}

func envPrefix() string {
	return strings.ToUpper(strings.ReplaceAll("eventmesh", "-", "_"))
}

func parseInt(s string) int {
	n := 0
	for _, r := range strings.TrimSpace(s) {
		if r < '0' || r > '9' {
			return 0
		}
		n = n*10 + int(r-'0')
		if n > 1<<20 {
			return 1 << 20
		}
	}
	return n
}
