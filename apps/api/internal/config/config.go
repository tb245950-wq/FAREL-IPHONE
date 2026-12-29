package config

import (
	"errors"
	"net/url"
	"os"
	"strconv"
)

type Config struct {
	Port               string
	DatabaseURL        string
	Origin             string
	MailDir            string
	SecureCookie       bool
	LoginFailureLimit  int
	LoginWindowMinutes int
}

func Load() (Config, error) {
	return load(os.Getenv)
}

func LoadRuntime() (Config, error) {
	cfg, err := load(func(key string) string {
		if key == "DATABASE_URL" {
			return os.Getenv("APP_DATABASE_URL")
		}
		return os.Getenv(key)
	})
	if err != nil {
		return Config{}, err
	}
	origin := os.Getenv("APP_ORIGIN")
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" || u.Path != "" || u.RawQuery != "" ||
		(u.Scheme != "https" && !(u.Scheme == "http" && (u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1"))) {
		return Config{}, errors.New("APP_ORIGIN must be HTTPS or local loopback HTTP")
	}
	cfg.Origin = origin
	cfg.MailDir = os.Getenv("MAIL_DIR")
	cfg.SecureCookie = u.Scheme == "https"
	cfg.LoginFailureLimit, cfg.LoginWindowMinutes = 5, 15
	for _, setting := range []struct {
		key    string
		target *int
	}{{"AUTH_LOGIN_FAILURE_LIMIT", &cfg.LoginFailureLimit}, {"AUTH_LOGIN_WINDOW_MINUTES", &cfg.LoginWindowMinutes}} {
		if value := os.Getenv(setting.key); value != "" {
			n, parseErr := strconv.Atoi(value)
			if parseErr != nil || n < 1 || n > 1440 {
				return Config{}, errors.New(setting.key + " must be an integer from 1 to 1440")
			}
			*setting.target = n
		}
	}
	if os.Getenv("APP_ENV") == "production" && !cfg.SecureCookie {
		return Config{}, errors.New("production APP_ORIGIN requires HTTPS")
	}
	return cfg, nil
}

func load(getenv func(string) string) (Config, error) {
	port := getenv("PORT")
	if port == "" {
		port = "8080"
	}
	n, err := strconv.Atoi(port)
	if err != nil || n < 1 || n > 65535 {
		return Config{}, errors.New("PORT must be an integer between 1 and 65535")
	}
	dsn := getenv("DATABASE_URL")
	u, err := url.Parse(dsn)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") || u.Hostname() == "" || u.Path == "" || u.User == nil || u.User.Username() == "" {
		return Config{}, errors.New("DATABASE_URL must be a PostgreSQL URL with host, database, and user")
	}
	return Config{Port: port, DatabaseURL: dsn}, nil
}
