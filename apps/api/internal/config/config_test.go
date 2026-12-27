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
