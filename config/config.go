package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

// Config holds all configuration for the application
type Config struct {
	App      AppConfig      `mapstructure:"app"`
	Server   ServerConfig   `mapstructure:"server"`
	Database DatabaseConfig `mapstructure:"database"`
	Redis    RedisConfig    `mapstructure:"redis"`
	JWT      JWTConfig      `mapstructure:"jwt"`
	MinIO    MinIOConfig    `mapstructure:"minio"`
}

// AppConfig holds application configuration
type AppConfig struct {
	Name        string `mapstructure:"name"`
	Environment string `mapstructure:"environment"`
	Debug       bool   `mapstructure:"debug"`
}

// ServerConfig holds server configuration
type ServerConfig struct {
	Host         string        `mapstructure:"host"`
	Port         int           `mapstructure:"port"`
	ReadTimeout  time.Duration `mapstructure:"read_timeout"`
	WriteTimeout time.Duration `mapstructure:"write_timeout"`
}

// DatabaseConfig holds database configuration - supports PostgreSQL and MySQL
type DatabaseConfig struct {
	Driver          string        `mapstructure:"driver"` // postgres or mysql
	Host            string        `mapstructure:"host"`
	Port            int           `mapstructure:"port"`
	User            string        `mapstructure:"user"`
	Password        string        `mapstructure:"password"`
	DBName          string        `mapstructure:"dbname"`
	SSLMode         string        `mapstructure:"sslmode"`
	MaxOpenConns    int           `mapstructure:"max_open_conns"`
	MaxIdleConns    int           `mapstructure:"max_idle_conns"`
	ConnMaxLifetime time.Duration `mapstructure:"conn_max_lifetime"`
	// MySQL specific
	Charset   string `mapstructure:"charset"`
	ParseTime bool   `mapstructure:"parse_time"`
	Loc       string `mapstructure:"loc"`
}

// RedisConfig holds Redis configuration
type RedisConfig struct {
	Host         string        `mapstructure:"host"`
	Port         int           `mapstructure:"port"`
	Password     string        `mapstructure:"password"`
	DB           int           `mapstructure:"db"`
	PoolSize     int           `mapstructure:"pool_size"`
	MinIdleConns int           `mapstructure:"min_idle_conns"`
	DialTimeout  time.Duration `mapstructure:"dial_timeout"`
	ReadTimeout  time.Duration `mapstructure:"read_timeout"`
	WriteTimeout time.Duration `mapstructure:"write_timeout"`
}

// JWTConfig holds JWT configuration
type JWTConfig struct {
	SecretKey       string        `mapstructure:"secret_key"`
	AccessTokenTTL  time.Duration `mapstructure:"access_token_ttl"`
	RefreshTokenTTL time.Duration `mapstructure:"refresh_token_ttl"`
	Issuer          string        `mapstructure:"issuer"`
}

// MinIOConfig holds MinIO/S3 storage configuration
type MinIOConfig struct {
	Endpoint  string `mapstructure:"endpoint"`
	AccessKey string `mapstructure:"access_key"`
	SecretKey string `mapstructure:"secret_key"`
	Bucket    string `mapstructure:"bucket"`
	UseSSL    bool   `mapstructure:"use_ssl"`
}

// Load loads configuration from file and environment variables
func Load(path string) (*Config, error) {
	if path != "" {
		viper.SetConfigFile(path)
	} else {
		viper.SetConfigName("config")
		viper.SetConfigType("yaml")
		viper.AddConfigPath("./config")
		viper.AddConfigPath(".")
	}

	// Environment variable overrides
	viper.AutomaticEnv()

	// Bind environment variables
	bindEnvVariables()

	// Read config file
	if err := viper.ReadInConfig(); err != nil {
		var configFileNotFoundError viper.ConfigFileNotFoundError
		if !errors.As(err, &configFileNotFoundError) {
			return nil, fmt.Errorf("failed to read config file: %w", err)
		}
		// Config file not found, will use env vars only
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	// Set defaults
	setDefaults(&cfg)

	// Validate config
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	return &cfg, nil
}

// LoadFromEnv loads configuration from environment variables only.
func LoadFromEnv() (*Config, error) {
	// Load .env file if exists (ignores error if file doesn't exist)
	_ = godotenv.Load() //nolint:errcheck // Intentionally ignore error if .env doesn't exist

	cfg := &Config{}

	// App config
	cfg.App.Name = getEnv("APP_NAME", "nexora")
	cfg.App.Environment = getEnv("APP_ENV", "development")
	cfg.App.Debug = getEnvBool("APP_DEBUG", true)

	// Server config
	cfg.Server.Host = getEnv("SERVER_HOST", "0.0.0.0")
	cfg.Server.Port = getEnvInt("SERVER_PORT", 8080)
	cfg.Server.ReadTimeout = getEnvDuration("SERVER_READ_TIMEOUT", 30*time.Second)
	cfg.Server.WriteTimeout = getEnvDuration("SERVER_WRITE_TIMEOUT", 30*time.Second)

	// Database config
	cfg.Database.Driver = getEnv("DB_DRIVER", "postgres")
	cfg.Database.Host = getEnv("DB_HOST", "localhost")
	cfg.Database.Port = getEnvInt("DB_PORT", 5432)
	cfg.Database.User = getEnv("DB_USER", "postgres")
	cfg.Database.Password = getEnv("DB_PASSWORD", "")
	cfg.Database.DBName = getEnv("DB_NAME", "nexora")
	cfg.Database.SSLMode = getEnv("DB_SSLMODE", "disable")
	cfg.Database.MaxOpenConns = getEnvInt("DB_MAX_OPEN_CONNS", 25)
	cfg.Database.MaxIdleConns = getEnvInt("DB_MAX_IDLE_CONNS", 5)
	cfg.Database.ConnMaxLifetime = getEnvDuration("DB_CONN_MAX_LIFETIME", 5*time.Minute)
	cfg.Database.Charset = getEnv("DB_CHARSET", "utf8mb4")
	cfg.Database.ParseTime = getEnvBool("DB_PARSE_TIME", true)
	cfg.Database.Loc = getEnv("DB_LOC", "Local")

	// Redis config
	cfg.Redis.Host = getEnv("REDIS_HOST", "localhost")
	cfg.Redis.Port = getEnvInt("REDIS_PORT", 6379)
	cfg.Redis.Password = getEnv("REDIS_PASSWORD", "")
	cfg.Redis.DB = getEnvInt("REDIS_DB", 0)
	cfg.Redis.PoolSize = getEnvInt("REDIS_POOL_SIZE", 10)
	cfg.Redis.MinIdleConns = getEnvInt("REDIS_MIN_IDLE_CONNS", 5)
	cfg.Redis.DialTimeout = getEnvDuration("REDIS_DIAL_TIMEOUT", 5*time.Second)
	cfg.Redis.ReadTimeout = getEnvDuration("REDIS_READ_TIMEOUT", 3*time.Second)
	cfg.Redis.WriteTimeout = getEnvDuration("REDIS_WRITE_TIMEOUT", 3*time.Second)

	// JWT config
	cfg.JWT.SecretKey = getEnv("JWT_SECRET_KEY", "change-this-secret-key-in-production")
	cfg.JWT.AccessTokenTTL = getEnvDuration("JWT_ACCESS_TOKEN_TTL", 15*time.Minute)
	cfg.JWT.RefreshTokenTTL = getEnvDuration("JWT_REFRESH_TOKEN_TTL", 7*24*time.Hour)
	cfg.JWT.Issuer = getEnv("JWT_ISSUER", "nexora")

	// MinIO config
	cfg.MinIO.Endpoint = getEnv("MINIO_ENDPOINT", "localhost:9000")
	cfg.MinIO.AccessKey = getEnv("MINIO_ACCESS_KEY", "minioadmin")
	cfg.MinIO.SecretKey = getEnv("MINIO_SECRET_KEY", "minioadmin")
	cfg.MinIO.Bucket = getEnv("MINIO_BUCKET", "nexora")
	cfg.MinIO.UseSSL = getEnvBool("MINIO_USE_SSL", false)

	return cfg, nil
}

// Validate validates the configuration
func (c *Config) Validate() error {
	if c.Database.Driver != "postgres" && c.Database.Driver != "mysql" {
		return fmt.Errorf("unsupported database driver: %s (supported: postgres, mysql)", c.Database.Driver)
	}

	if c.JWT.SecretKey == "" {
		return fmt.Errorf("JWT secret key is required")
	}

	if len(c.JWT.SecretKey) < 32 {
		return fmt.Errorf("JWT secret key must be at least 32 characters")
	}

	return nil
}

// IsProduction checks if environment is production
func (c *Config) IsProduction() bool {
	return c.App.Environment == "production"
}

// IsDevelopment checks if environment is development
func (c *Config) IsDevelopment() bool {
	return c.App.Environment == "development"
}

func bindEnvVariables() {
	// App - errors from BindEnv are safe to ignore as they only occur for invalid keys
	_ = viper.BindEnv("app.name", "APP_NAME")       //nolint:errcheck // BindEnv only errors on invalid key
	_ = viper.BindEnv("app.environment", "APP_ENV") //nolint:errcheck // BindEnv only errors on invalid key
	_ = viper.BindEnv("app.debug", "APP_DEBUG")     //nolint:errcheck // BindEnv only errors on invalid key

	// Server
	_ = viper.BindEnv("server.host", "SERVER_HOST") //nolint:errcheck // BindEnv only errors on invalid key
	_ = viper.BindEnv("server.port", "SERVER_PORT") //nolint:errcheck // BindEnv only errors on invalid key

	// Database
	_ = viper.BindEnv("database.driver", "DB_DRIVER")     //nolint:errcheck // BindEnv only errors on invalid key
	_ = viper.BindEnv("database.host", "DB_HOST")         //nolint:errcheck // BindEnv only errors on invalid key
	_ = viper.BindEnv("database.port", "DB_PORT")         //nolint:errcheck // BindEnv only errors on invalid key
	_ = viper.BindEnv("database.user", "DB_USER")         //nolint:errcheck // BindEnv only errors on invalid key
	_ = viper.BindEnv("database.password", "DB_PASSWORD") //nolint:errcheck // BindEnv only errors on invalid key
	_ = viper.BindEnv("database.dbname", "DB_NAME")       //nolint:errcheck // BindEnv only errors on invalid key
	_ = viper.BindEnv("database.sslmode", "DB_SSLMODE")   //nolint:errcheck // BindEnv only errors on invalid key

	// Redis
	_ = viper.BindEnv("redis.host", "REDIS_HOST")         //nolint:errcheck // BindEnv only errors on invalid key
	_ = viper.BindEnv("redis.port", "REDIS_PORT")         //nolint:errcheck // BindEnv only errors on invalid key
	_ = viper.BindEnv("redis.password", "REDIS_PASSWORD") //nolint:errcheck // BindEnv only errors on invalid key
	_ = viper.BindEnv("redis.db", "REDIS_DB")             //nolint:errcheck // BindEnv only errors on invalid key

	// JWT
	_ = viper.BindEnv("jwt.secret_key", "JWT_SECRET_KEY")               //nolint:errcheck // BindEnv only errors on invalid key
	_ = viper.BindEnv("jwt.access_token_ttl", "JWT_ACCESS_TOKEN_TTL")   //nolint:errcheck // BindEnv only errors on invalid key
	_ = viper.BindEnv("jwt.refresh_token_ttl", "JWT_REFRESH_TOKEN_TTL") //nolint:errcheck // BindEnv only errors on invalid key
}

func setDefaults(cfg *Config) {
	if cfg.Server.Port == 0 {
		cfg.Server.Port = 8080
	}
	if cfg.Server.ReadTimeout == 0 {
		cfg.Server.ReadTimeout = 30 * time.Second
	}
	if cfg.Server.WriteTimeout == 0 {
		cfg.Server.WriteTimeout = 30 * time.Second
	}
	if cfg.Database.Driver == "" {
		cfg.Database.Driver = "postgres"
	}
	if cfg.Database.MaxOpenConns == 0 {
		cfg.Database.MaxOpenConns = 25
	}
	if cfg.Database.MaxIdleConns == 0 {
		cfg.Database.MaxIdleConns = 5
	}
	if cfg.Database.ConnMaxLifetime == 0 {
		cfg.Database.ConnMaxLifetime = 5 * time.Minute
	}
	if cfg.JWT.AccessTokenTTL == 0 {
		cfg.JWT.AccessTokenTTL = 15 * time.Minute
	}
	if cfg.JWT.RefreshTokenTTL == 0 {
		cfg.JWT.RefreshTokenTTL = 7 * 24 * time.Hour
	}
}

// Helper functions for environment variables
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if result, err := strconv.Atoi(value); err == nil {
			return result
		}
	}
	return defaultValue
}

func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		return value == "true" || value == "1" || value == "yes"
	}
	return defaultValue
}

func getEnvDuration(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if d, err := time.ParseDuration(value); err == nil {
			return d
		}
	}
	return defaultValue
}
