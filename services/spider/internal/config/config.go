package config

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"time"

	"github.com/Hassan-ach/boogle/services/spider/internal/policy"
)

type RabbitMqConfig struct {
	Protocol string
	User     string
	Password Secret
	Host     string
	Port     int
	JobQueue string
}

type RedisConfig struct {
	Addr     string
	Password Secret
	DB       int
	Port     int
}

type PSQLConfig struct {
	Host     string
	Port     int
	User     string
	DBname   string
	Password Secret

	MaxOpenConns    int
	MaxIdleConns    int
	MaxConnLifetime time.Duration

	BatchSize int
}

type StoreConfig struct {
	Cache RedisConfig
	DB    PSQLConfig
}

type AppConfig struct {
	MaxCrawlers        int
	MaxConcurrentFetch int

	LogsPath string

	ClawlerDelay int

	HttpTimeout    int
	CrawlerTimeout int

	JobQueue string
}

type Config struct {
	App      AppConfig
	Store    StoreConfig
	RabbitMq RabbitMqConfig
	Policy   policy.Config
}

func LoadConfig() (*Config, error) {
	c := &Config{
		App:      loadAppConfig(),
		Store:    loadStoreConfig(),
		RabbitMq: loadRabbitMqConfig(),
		Policy:   loadPolicyConfig(),
	}

	return c, nil
}

func (c Config) Redacted() Config {
	return c
}

// Secret is a password that cannot be printed by accident.
type Secret string

func (s Secret) String() string {
	if s == "" {
		return ""
	}
	return "[redacted]"
}

func (s Secret) GoString() string {
	return s.String()
}

func (s Secret) LogValue() slog.Value {
	if s == "" {
		return slog.StringValue("")
	}
	return slog.StringValue("[redacted]")
}

func (s Secret) MarshalJSON() ([]byte, error) {
	return json.Marshal(s.String())
}

func (s Secret) Reveal() string {
	return string(s)
}

func loadPolicyConfig() policy.Config {
	c := policy.DefaultConfig()

	c.RedisPrefix = getWithDefault("SPIDER_REDIS_PREFIX", c.RedisPrefix)
	c.UserAgent = getWithDefault("SPIDER_USER_AGENT", c.UserAgent)

	c.URLStateTTL = secondsWithDefault("URL_STATE_TTL_SEC", c.URLStateTTL)
	c.RobotsTTL = secondsWithDefault("ROBOTS_TTL_SEC", c.RobotsTTL)
	c.HostColdPeriod = secondsWithDefault("HOST_COLD_PERIOD_SEC", c.HostColdPeriod)
	c.MinCrawlDelay = secondsWithDefault("MIN_CRAWL_DELAY_SEC", c.MinCrawlDelay)

	c.DeadHostBase = secondsWithDefault("DEAD_HOST_BASE_SEC", c.DeadHostBase)
	c.DeadProbeAfter = secondsWithDefault("DEAD_HOST_PROBE_AFTER_SEC", c.DeadProbeAfter)
	c.DeadHostMaxExp = getIntWithDefault("DEAD_HOST_MAX_EXP", c.DeadHostMaxExp)

	c.HostCooldownBase = secondsWithDefault("HOST_COOLDOWN_BASE_SEC", c.HostCooldownBase)
	c.HostCooldownMaxExp = getIntWithDefault("HOST_COOLDOWN_MAX_EXP", c.HostCooldownMaxExp)

	c.URLBackoffBase = secondsWithDefault("URL_BACKOFF_BASE_SEC", c.URLBackoffBase)
	c.URLBackoffMax = secondsWithDefault("URL_BACKOFF_MAX_SEC", c.URLBackoffMax)

	c.DelayedPromoteBatch = getIntWithDefault("DELAYED_PROMOTE_BATCH", c.DelayedPromoteBatch)
	c.FrontierPopBatch = getIntWithDefault("FRONTIER_POP_BATCH",
		getIntWithDefault("REDIS_MAX_RETRY", c.FrontierPopBatch))
	c.MaxPagesPerHost = getIntWithDefault("MAX_PAGES_PER_HOST", c.MaxPagesPerHost)
	c.URLMaxAttempts = getIntWithDefault("URL_MAX_ATTEMPTS", c.URLMaxAttempts)
	c.MaxRedirects = getIntWithDefault("MAX_REDIRECTS", c.MaxRedirects)
	c.MaxBodyBytes = getIntWithDefault("MAX_BODY_BYTES", c.MaxBodyBytes)
	return c
}

func secondsWithDefault(key string, fallback time.Duration) time.Duration {
	raw := getWithDefault(key, "")
	if raw == "" {
		return fallback
	}
	secs, err := strconv.Atoi(raw)
	if err != nil || secs <= 0 {
		fmt.Printf("%s=%q is not a positive number of seconds; using %s\n", key, raw, fallback)
		return fallback
	}
	return time.Duration(secs) * time.Second
}

func loadRabbitMqConfig() RabbitMqConfig {
	return RabbitMqConfig{
		Protocol: getWithDefault("RABBITMQ_PROTOCOL", "amqp"),
		User:     getWithDefault("RABBITMQ_USER", "guest"),
		Password: Secret(getWithDefault("RABBITMQ_PASSWORD", "guest")),
		Host:     getWithDefault("RABBITMQ_HOST", "localhost"),
		Port:     getIntWithDefault("RABBITMQ_PORT", 5672),
		JobQueue: jobQueueName(),
	}
}

func loadStoreConfig() StoreConfig {
	return StoreConfig{
		Cache: loadRedisConfig(),
		DB:    loadDatabaseConfig(),
	}
}

func loadDatabaseConfig() PSQLConfig {
	return PSQLConfig{
		Host:            getWithDefault("PG_HOST", "localhost"),
		Port:            getIntWithDefault("PG_PORT", 5432),
		User:            getWithDefault("PG_USER", "admin"),
		Password:        Secret(getWithDefault("PG_PASSWORD", "1234")),
		DBname:          getWithDefault("PG_DBNAME", "se"),
		MaxOpenConns:    getIntWithDefault("PG_MAX_OPEN_CONNS", 20),
		MaxIdleConns:    getIntWithDefault("PG_MAX_IDLE_CONNS", 20),
		MaxConnLifetime: time.Second * time.Duration(getIntWithDefault("PG_MAX_CONN_LIFETIME", 0)),
		BatchSize:       getIntWithDefault("PG_BATCH_SIZE", 30),
	}
}

func loadRedisConfig() RedisConfig {
	return RedisConfig{
		Addr:     getWithDefault("REDIS_ADDR", "localhost"),
		Password: Secret(getWithDefault("REDIS_PASSWORD", "")),
		Port:     getIntWithDefault("REDIS_PORT", 6379),
		DB:       getIntWithDefault("REDIS_DB", 1),
	}
}

func loadAppConfig() AppConfig {
	return AppConfig{
		MaxCrawlers:        getIntWithDefault("MAX_CRAWLERS", 20),
		CrawlerTimeout:     getIntWithDefault("CRAWLER_TIMEOUT", 60),
		HttpTimeout:        getIntWithDefault("HTTP_TIMEOUT", 60),
		MaxConcurrentFetch: getIntWithDefault("MAX_CONCURRENT_FETCH", 200),
		LogsPath:           getWithDefault("LOGS_PATH", "./logs.json"),
		ClawlerDelay:       getIntWithDefault("CRAWLER_DELAY", 200),
		JobQueue:           jobQueueName(),
	}
}

func jobQueueName() string {
	if queue := os.Getenv("RABBITMQ_QUEUE"); queue != "" {
		return queue
	}
	if queue := os.Getenv("RABBITMQ_JOB_QUEUE"); queue != "" {
		return queue
	}
	return "indexer.jobs"
}

func getWithDefault(key, defaultValue string) string {
	k := os.Getenv(key)
	if k == "" {
		return defaultValue
	}
	return k
}

func getIntWithDefault(key string, defaultValue int) int {
	k := getWithDefault(key, "")
	v, err := strconv.Atoi(k)
	if err != nil {
		return defaultValue
	}
	return v
}
