package mongodb

import (
	"strings"
	"testing"
	"time"
)

func validConfig() Config {
	c := DefaultConfig()
	c.URI = "mongodb://localhost:27017"
	c.Database = "lifesim"
	return c
}

func TestConfigValidate(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(*Config)
		wantErr string // substring; empty means valid
	}{
		{"valid", func(*Config) {}, ""},
		{"valid srv", func(c *Config) { c.URI = "mongodb+srv://u:p@cluster0.example.net/x" }, ""},
		{"valid multi host", func(c *Config) { c.URI = "mongodb://h1:27017,h2:27017/?replicaSet=rs0" }, ""},
		{"missing uri", func(c *Config) { c.URI = "" }, "uri is required"},
		{"bad scheme", func(c *Config) { c.URI = "http://localhost" }, "must start with"},
		{"missing db", func(c *Config) { c.Database = "" }, "database name is required"},
		{"bad db chars", func(c *Config) { c.Database = "my.db" }, "invalid characters"},
		{"zero max pool", func(c *Config) { c.MaxPoolSize = 0; c.MinPoolSize = 0 }, "max pool size"},
		{"min > max", func(c *Config) { c.MinPoolSize = 200 }, "must not exceed"},
		{"negative timeout", func(c *Config) { c.ConnectTimeout = -time.Second }, "must not be negative"},
		{"bad read pref", func(c *Config) { c.ReadPreference = "whatever" }, "read preference"},
		{"bad write concern", func(c *Config) { c.WriteConcern = "0" }, "write concern"},
		{"bad compressor", func(c *Config) { c.Compressors = []string{"gzip"} }, "compressor"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := validConfig()
			tt.mutate(&c)
			err := c.Validate()
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("error = %v, want substring %q", err, tt.wantErr)
			}
		})
	}
}

func TestRedactURI(t *testing.T) {
	tests := map[string]string{
		"mongodb://localhost:27017":                         "mongodb://localhost:27017",
		"mongodb://user:p%40ss@localhost:27017/db":          "mongodb://***:***@localhost:27017/db",
		"mongodb+srv://u:p@cluster.example.net/?retry=true": "mongodb+srv://***:***@cluster.example.net/?retry=true",
		"mongodb://u:p@h1:1,h2:2/db?authSource=admin":       "mongodb://***:***@h1:1,h2:2/db?authSource=admin",
		"not a uri": "not a uri",
	}
	for in, want := range tests {
		if got := redactURI(in); got != want {
			t.Errorf("redactURI(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestConfigStringNeverLeaksPassword(t *testing.T) {
	c := validConfig()
	c.URI = "mongodb://admin:supersecret@localhost:27017"
	if s := c.String(); strings.Contains(s, "supersecret") {
		t.Fatalf("String() leaked credentials: %s", s)
	}
}

func TestLoadConfigFromEnv(t *testing.T) {
	t.Setenv("MONGODB_URI", "mongodb://localhost:27017")
	t.Setenv("MONGODB_DATABASE", "lifesim_test")
	t.Setenv("MONGODB_MAX_POOL_SIZE", "50")
	t.Setenv("MONGODB_MIN_POOL_SIZE", "2")
	t.Setenv("MONGODB_SLOW_QUERY_THRESHOLD", "1s")
	t.Setenv("MONGODB_DISABLE_RETRY_WRITES", "true")
	t.Setenv("MONGODB_COMPRESSORS", "zstd, snappy")

	cfg, err := LoadConfigFromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Database != "lifesim_test" || cfg.MaxPoolSize != 50 || cfg.MinPoolSize != 2 {
		t.Fatalf("unexpected cfg: %+v", cfg)
	}
	if cfg.SlowQueryThreshold != time.Second || !cfg.DisableRetryWrites {
		t.Fatalf("unexpected cfg: %+v", cfg)
	}
	if len(cfg.Compressors) != 2 || cfg.Compressors[0] != "zstd" {
		t.Fatalf("compressors = %v", cfg.Compressors)
	}
	// defaults preserved for untouched fields
	if cfg.ConnectRetries != DefaultConfig().ConnectRetries {
		t.Fatalf("default overwritten: %+v", cfg)
	}
}

func TestLoadConfigFromEnvInvalid(t *testing.T) {
	t.Setenv("MONGODB_URI", "mongodb://localhost:27017")
	t.Setenv("MONGODB_DATABASE", "x")
	t.Setenv("MONGODB_CONNECT_TIMEOUT", "banana")
	t.Setenv("MONGODB_MAX_POOL_SIZE", "-1")

	_, err := LoadConfigFromEnv()
	if err == nil {
		t.Fatal("expected error")
	}
	for _, want := range []string{"MONGODB_CONNECT_TIMEOUT", "MONGODB_MAX_POOL_SIZE"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q should mention %s", err, want)
		}
	}
}
