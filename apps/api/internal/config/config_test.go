package config

import "testing"

func TestLoad(t *testing.T) {
	for _, tc := range []struct {
		name string
		port string
		dsn  string
		ok   bool
	}{
		{"valid default port", "", "postgres://user:pass@localhost:5432/db?sslmode=disable", true},
		{"missing database", "", "", false},
		{"invalid database", "", "http://localhost/db", false},
		{"invalid port", "0", "postgres://user:pass@localhost/db", false},
		{"port too large", "65536", "postgres://user:pass@localhost/db", false},
		{"invalid port text", "abc", "postgres://user:pass@localhost/db", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg, err := load(func(key string) string {
				if key == "PORT" {
					return tc.port
				}
				return tc.dsn
			})
			if (err == nil) != tc.ok {
				t.Fatalf("load error = %v; want success %v", err, tc.ok)
			}
			if tc.ok && cfg.Port != "8080" {
				t.Fatalf("default port = %q", cfg.Port)
			}
		})
	}
}

func TestRuntimeLoginPolicy(t *testing.T) {
	t.Setenv("APP_DATABASE_URL", "postgres://app:synthetic@localhost:5432/test")
	t.Setenv("APP_ORIGIN", "http://localhost:3001")
	t.Setenv("APP_ENV", "development")
	t.Setenv("AUTH_LOGIN_FAILURE_LIMIT", "7")
	t.Setenv("AUTH_LOGIN_WINDOW_MINUTES", "20")
	cfg, err := LoadRuntime()
	if err != nil || cfg.LoginFailureLimit != 7 || cfg.LoginWindowMinutes != 20 {
		t.Fatalf("runtime login policy: %+v, %v", cfg, err)
	}
	t.Setenv("AUTH_LOGIN_FAILURE_LIMIT", "0")
	if _, err := LoadRuntime(); err == nil {
		t.Fatal("invalid login limit accepted")
	}
	t.Setenv("AUTH_LOGIN_FAILURE_LIMIT", "5")
	t.Setenv("APP_ENV", "production")
	if _, err := LoadRuntime(); err == nil {
		t.Fatal("production HTTP origin accepted")
	}
	t.Setenv("APP_ORIGIN", "https://portal.example.test")
	if cfg, err := LoadRuntime(); err != nil || !cfg.SecureCookie {
		t.Fatal("HTTPS origin did not enable secure cookies")
	}
}
