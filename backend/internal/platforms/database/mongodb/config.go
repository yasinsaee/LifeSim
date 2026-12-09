package mongodb

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Supported read preference modes.
const (
	ReadPrefPrimary            = "primary"
	ReadPrefPrimaryPreferred   = "primaryPreferred"
	ReadPrefSecondary          = "secondary"
	ReadPrefSecondaryPreferred = "secondaryPreferred"
	ReadPrefNearest            = "nearest"
)

// Supported write concerns. An empty value keeps the driver/URI default.
const (
	WriteConcernMajority = "majority"
)

type Config struct {
	// URI is the MongoDB connection string (mongodb:// or mongodb+srv://).
	URI string
	// Database is the default database used by Client.Database.
	Database string
	// AppName is sent to the server and shows up in logs and profiler output.
	AppName string

	// ConnectTimeout bounds establishing a single TCP connection.
	ConnectTimeout time.Duration
	// ServerSelectionTimeout bounds how long the driver waits for a suitable server.
	ServerSelectionTimeout time.Duration
	// OperationTimeout is the driver-level (CSOT) timeout applied to an
	// operation when its context has no deadline. Zero disables it.
	OperationTimeout time.Duration

	// MaxPoolSize / MinPoolSize bound the connection pool per server.
	MaxPoolSize uint64
	MinPoolSize uint64
	// MaxConnIdleTime closes connections idle for longer than this.
	MaxConnIdleTime time.Duration

	// DisableRetryWrites / DisableRetryReads turn off the driver's
	// retryable reads/writes, which are enabled by default.
	DisableRetryWrites bool
	DisableRetryReads  bool

	// ReadPreference is one of the ReadPref* constants. Empty means primary.
	ReadPreference string
	// WriteConcern is "" (driver/URI default) or WriteConcernMajority.
	WriteConcern string
	// Compressors enables wire compression: snappy, zlib, zstd.
	Compressors []string

	// SlowQueryThreshold: commands slower than this are logged as warnings.
	// Zero disables slow-command logging.
	SlowQueryThreshold time.Duration

	// ConnectRetries is the number of additional connection attempts made at
	// startup (the first attempt is not counted). Useful when the database
	// container starts after the application.
	ConnectRetries int
	// ConnectRetryBackoff is the initial delay between attempts; it doubles
	// after every failure up to maxConnectBackoff.
	ConnectRetryBackoff time.Duration
}

const maxConnectBackoff = 10 * time.Second

func DefaultConfig() Config {
	return Config{
		AppName:                "lifesim",
		ConnectTimeout:         10 * time.Second,
		ServerSelectionTimeout: 5 * time.Second,
		OperationTimeout:       0,
		MaxPoolSize:            100,
		MinPoolSize:            5,
		MaxConnIdleTime:        5 * time.Minute,
		ReadPreference:         ReadPrefPrimary,
		WriteConcern:           WriteConcernMajority,
		SlowQueryThreshold:     200 * time.Millisecond,
		ConnectRetries:         5,
		ConnectRetryBackoff:    500 * time.Millisecond,
	}
}

// LoadConfigFromEnv builds a Config from DefaultConfig overridden by
// MONGODB_* environment variables:
//
//	MONGODB_URI                     (required)
//	MONGODB_DATABASE                (required)
//	MONGODB_APP_NAME
//	MONGODB_CONNECT_TIMEOUT         e.g. 10s
//	MONGODB_SERVER_SELECTION_TIMEOUT
//	MONGODB_OPERATION_TIMEOUT
//	MONGODB_MAX_POOL_SIZE
//	MONGODB_MIN_POOL_SIZE
//	MONGODB_MAX_CONN_IDLE_TIME
//	MONGODB_DISABLE_RETRY_WRITES    true|false
//	MONGODB_DISABLE_RETRY_READS     true|false
//	MONGODB_READ_PREFERENCE
//	MONGODB_WRITE_CONCERN
//	MONGODB_COMPRESSORS             comma separated
//	MONGODB_SLOW_QUERY_THRESHOLD
//	MONGODB_CONNECT_RETRIES
//	MONGODB_CONNECT_RETRY_BACKOFF
//
// The returned Config is already validated.
func LoadConfigFromEnv() (Config, error) {
	cfg := DefaultConfig()
	var errs []error

	setString(&cfg.URI, "MONGODB_URI")
	setString(&cfg.Database, "MONGODB_DATABASE")
	setString(&cfg.AppName, "MONGODB_APP_NAME")
	setString(&cfg.ReadPreference, "MONGODB_READ_PREFERENCE")
	setString(&cfg.WriteConcern, "MONGODB_WRITE_CONCERN")

	errs = append(errs,
		setDuration(&cfg.ConnectTimeout, "MONGODB_CONNECT_TIMEOUT"),
		setDuration(&cfg.ServerSelectionTimeout, "MONGODB_SERVER_SELECTION_TIMEOUT"),
		setDuration(&cfg.OperationTimeout, "MONGODB_OPERATION_TIMEOUT"),
		setDuration(&cfg.MaxConnIdleTime, "MONGODB_MAX_CONN_IDLE_TIME"),
		setDuration(&cfg.SlowQueryThreshold, "MONGODB_SLOW_QUERY_THRESHOLD"),
		setDuration(&cfg.ConnectRetryBackoff, "MONGODB_CONNECT_RETRY_BACKOFF"),
		setUint64(&cfg.MaxPoolSize, "MONGODB_MAX_POOL_SIZE"),
		setUint64(&cfg.MinPoolSize, "MONGODB_MIN_POOL_SIZE"),
		setInt(&cfg.ConnectRetries, "MONGODB_CONNECT_RETRIES"),
		setBool(&cfg.DisableRetryWrites, "MONGODB_DISABLE_RETRY_WRITES"),
		setBool(&cfg.DisableRetryReads, "MONGODB_DISABLE_RETRY_READS"),
	)

	if v, ok := os.LookupEnv("MONGODB_COMPRESSORS"); ok {
		cfg.Compressors = splitCSV(v)
	}

	if err := errors.Join(errs...); err != nil {
		return Config{}, fmt.Errorf("mongodb: invalid environment: %w", err)
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) Validate() error {
	var errs []error

	switch {
	case strings.TrimSpace(c.URI) == "":
		errs = append(errs, errors.New("uri is required"))
	case !strings.HasPrefix(c.URI, "mongodb://") && !strings.HasPrefix(c.URI, "mongodb+srv://"):
		errs = append(errs, errors.New("uri must start with mongodb:// or mongodb+srv://"))
	}

	if err := validateDatabaseName(c.Database); err != nil {
		errs = append(errs, err)
	}

	if c.ConnectTimeout < 0 || c.ServerSelectionTimeout < 0 || c.OperationTimeout < 0 ||
		c.MaxConnIdleTime < 0 || c.SlowQueryThreshold < 0 || c.ConnectRetryBackoff < 0 {
		errs = append(errs, errors.New("durations must not be negative"))
	}
	if c.ConnectRetries < 0 {
		errs = append(errs, errors.New("connect retries must not be negative"))
	}
	if c.MaxPoolSize == 0 {
		errs = append(errs, errors.New("max pool size must be greater than zero"))
	}
	if c.MinPoolSize > c.MaxPoolSize {
		errs = append(errs, fmt.Errorf("min pool size (%d) must not exceed max pool size (%d)", c.MinPoolSize, c.MaxPoolSize))
	}

	switch c.ReadPreference {
	case "", ReadPrefPrimary, ReadPrefPrimaryPreferred, ReadPrefSecondary, ReadPrefSecondaryPreferred, ReadPrefNearest:
	default:
		errs = append(errs, fmt.Errorf("unsupported read preference %q", c.ReadPreference))
	}

	switch c.WriteConcern {
	case "", WriteConcernMajority:
	default:
		errs = append(errs, fmt.Errorf("unsupported write concern %q", c.WriteConcern))
	}

	for _, comp := range c.Compressors {
		switch comp {
		case "snappy", "zlib", "zstd":
		default:
			errs = append(errs, fmt.Errorf("unsupported compressor %q", comp))
		}
	}

	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("mongodb: invalid config: %w", err)
	}
	return nil
}

func (c Config) RedactedURI() string { return redactURI(c.URI) }

func (c Config) String() string {
	return fmt.Sprintf("mongodb.Config{uri=%s db=%s app=%s pool=%d-%d}",
		c.RedactedURI(), c.Database, c.AppName, c.MinPoolSize, c.MaxPoolSize)
}

func validateDatabaseName(name string) error {
	switch {
	case name == "":
		return errors.New("database name is required")
	case len(name) > 63:
		return errors.New("database name must be at most 63 characters")
	case strings.ContainsAny(name, "/\\. \"$*<>:|?\x00"):
		return fmt.Errorf("database name %q contains invalid characters", name)
	}
	return nil
}

func redactURI(uri string) string {
	scheme := strings.Index(uri, "://")
	if scheme < 0 {
		return uri
	}
	rest := uri[scheme+3:]
	hostEnd := strings.Index(rest, "/")
	if hostEnd < 0 {
		hostEnd = len(rest)
	}
	at := strings.LastIndex(rest[:hostEnd], "@")
	if at < 0 {
		return uri
	}
	return uri[:scheme+3] + "***:***@" + rest[at+1:]
}

func setString(dst *string, key string) {
	if v, ok := os.LookupEnv(key); ok && strings.TrimSpace(v) != "" {
		*dst = strings.TrimSpace(v)
	}
}

func setDuration(dst *time.Duration, key string) error {
	v, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(v) == "" {
		return nil
	}
	d, err := time.ParseDuration(strings.TrimSpace(v))
	if err != nil {
		return fmt.Errorf("%s: %w", key, err)
	}
	*dst = d
	return nil
}

func setUint64(dst *uint64, key string) error {
	v, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(v) == "" {
		return nil
	}
	n, err := strconv.ParseUint(strings.TrimSpace(v), 10, 64)
	if err != nil {
		return fmt.Errorf("%s: %w", key, err)
	}
	*dst = n
	return nil
}

func setInt(dst *int, key string) error {
	v, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(v) == "" {
		return nil
	}
	n, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil {
		return fmt.Errorf("%s: %w", key, err)
	}
	*dst = n
	return nil
}

func setBool(dst *bool, key string) error {
	v, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(v) == "" {
		return nil
	}
	b, err := strconv.ParseBool(strings.TrimSpace(v))
	if err != nil {
		return fmt.Errorf("%s: %w", key, err)
	}
	*dst = b
	return nil
}

func splitCSV(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
