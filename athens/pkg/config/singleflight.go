package config

// SingleFlight holds the various
// backend configurations for a distributed
// lock or single flight mechanism.
// SingleFlight 保存分布式锁或 single flight 机制的各种后端配置。
type SingleFlight struct {
	Etcd          *Etcd
	Redis         *Redis
	RedisSentinel *RedisSentinel
	GCP           *GCP
}

// Etcd holds client side configuration
// that helps Athens connect to the
// Etcd backends.
// Etcd 保存帮助 Athens 连接到 Etcd 后端的客户端配置。
type Etcd struct {
	Endpoints string `envconfig:"ATHENS_ETCD_ENDPOINTS"`
}

// Redis holds the client side configuration
// to connect to redis as a SingleFlight implementation.
// Redis 保存作为 SingleFlight 实现连接到 Redis 的客户端配置。
type Redis struct {
	Endpoint   string `envconfig:"ATHENS_REDIS_ENDPOINT"`
	Password   string `envconfig:"ATHENS_REDIS_PASSWORD"`
	LockConfig *RedisLockConfig
}

// RedisSentinel is the configuration for using redis with sentinel
// for SingleFlight.
// RedisSentinel 是使用带有哨兵的 Redis 作为 SingleFlight 的配置。
type RedisSentinel struct {
	Endpoints        []string `envconfig:"ATHENS_REDIS_SENTINEL_ENDPOINTS"`
	MasterName       string   `envconfig:"ATHENS_REDIS_SENTINEL_MASTER_NAME"`
	SentinelPassword string   `envconfig:"ATHENS_REDIS_SENTINEL_PASSWORD"`
	RedisUsername    string   `envconfig:"ATHENS_REDIS_USERNAME"`
	RedisPassword    string   `envconfig:"ATHENS_REDIS_PASSWORD"`
	LockConfig       *RedisLockConfig
}

// RedisLockConfig is the configuration for redis locking.
// RedisLockConfig 是 Redis 锁定的配置。
type RedisLockConfig struct {
	Timeout    int `envconfig:"ATHENS_REDIS_LOCK_TIMEOUT"`
	TTL        int `envconfig:"ATHENS_REDIS_LOCK_TTL"`
	MaxRetries int `envconfig:"ATHENS_REDIS_LOCK_MAX_RETRIES"`
}

// DefaultRedisLockConfig returns the default redis locking configuration.
// DefaultRedisLockConfig 返回默认的 Redis 锁定配置。
func DefaultRedisLockConfig() *RedisLockConfig {
	return &RedisLockConfig{
		TTL:        900,
		Timeout:    15,
		MaxRetries: 10,
	}
}

// GCP is the configuration for GCP locking.
// GCP 是 GCP 锁定的配置。
type GCP struct {
	StaleThreshold int `envconfig:"ATHENS_GCP_STALE_THRESHOLD"`
}

// DefaultGCPConfig returns the default GCP locking configuration.
// DefaultGCPConfig 返回默认的 GCP 锁定配置。
func DefaultGCPConfig() *GCP {
	return &GCP{
		StaleThreshold: 120,
	}
}
