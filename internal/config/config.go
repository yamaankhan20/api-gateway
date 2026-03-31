package config

import (
	"time"

	"github.com/spf13/viper"
)

// Config represents the complete configuration structure
type Config struct {
	ServiceName    string               `mapstructure:"service_name"`
	Environment    string               `mapstructure:"environment"` // development, staging, production
	Server         ServerConfig         `mapstructure:"server"`
	Consul         ConsulConfig         `mapstructure:"consul"`
	Redis          RedisConfig          `mapstructure:"redis"`
	JWT            JWTConfig            `mapstructure:"jwt"`
	RateLimit      RateLimitConfig      `mapstructure:"rate_limit"`
	LoadBalancer   LoadBalancerConfig   `mapstructure:"load_balancer"`
	Logging        LoggingConfig        `mapstructure:"logging"`
	Metrics        MetricsConfig        `mapstructure:"metrics"`
	Tracing        TracingConfig        `mapstructure:"tracing"`
	CircuitBreaker CircuitBreakerConfig `mapstructure:"circuit_breaker"`
	CORS           CORSConfig           `mapstructure:"cors"`
	Routes         []RouteConfig        `mapstructure:"routes"` // Static routes (optional)
}

type ServerConfig struct {
	Addr             string        `mapstructure:"addr"`              // e.g., ":8080" or "0.0.0.0:8080"
	ReadTimeOut      time.Duration `mapstructure:"read_timeout"`      // Max time to read request
	WriteTimeOut     time.Duration `mapstructure:"write_timeout"`     // Max time to write response
	IdleTimeout      time.Duration `mapstructure:"idle_timeout"`      // Max time for keep-alive
	MaxHeaderBytes   int           `mapstructure:"max_header_bytes"`  // Max request header size
	BodyLimit        int64         `mapstructure:"body_limit"`        // Max request body size in bytes
	EnableHTTP2      bool          `mapstructure:"enable_http2"`      // Enable HTTP/2 support
	GracefulShutdown time.Duration `mapstructure:"graceful_shutdown"` // Time to wait for existing connections
}

type ConsulConfig struct {
	Addr                string        `mapstructure:"addr"`                  // Consul address: localhost:8500
	Token               string        `mapstructure:"token"`                 // ACL token if enabled
	Datacenter          string        `mapstructure:"datacenter"`            // Consul datacenter
	ServiceName         string        `mapstructure:"service_name"`          // Gateway service name in Consul
	ServiceID           string        `mapstructure:"service_id"`            // Unique service ID
	ServiceTags         []string      `mapstructure:"service_tags"`          // Tags for service discovery
	HealthCheckInterval time.Duration `mapstructure:"health_check_interval"` // Health check interval
	HealthCheckTimeout  time.Duration `mapstructure:"health_check_timeout"`  // Health check timeout
	DeregisterCritical  time.Duration `mapstructure:"deregister_critical"`   // Deregister after critical
	WatchInterval       time.Duration `mapstructure:"watch_interval"`        // Watch for service changes
}

type RedisConfig struct {
	Addr         string        `mapstructure:"addr"`           // Redis address: localhost:6379
	Password     string        `mapstructure:"password"`       // Redis password (if any)
	DB           int           `mapstructure:"db"`             // Redis database number
	PoolSize     int           `mapstructure:"pool_size"`      // Connection pool size
	MinIdleConns int           `mapstructure:"min_idle_conns"` // Minimum idle connections
	DialTimeout  time.Duration `mapstructure:"dial_timeout"`   // Connection timeout
	ReadTimeout  time.Duration `mapstructure:"read_timeout"`   // Read timeout
	WriteTimeout time.Duration `mapstructure:"write_timeout"`  // Write timeout
}

type JWTConfig struct {
	Secret            string        `mapstructure:"secret"`             // JWT secret key (for HS256)
	PublicKeyPath     string        `mapstructure:"public_key_path"`    // Path to public key (for RS256)
	PrivateKeyPath    string        `mapstructure:"private_key_path"`   // Path to private key (for RS256)
	SigningMethod     string        `mapstructure:"signing_method"`     // HS256, RS256, etc.
	Expiration        time.Duration `mapstructure:"expiration"`         // Token expiration time
	RefreshExpiration time.Duration `mapstructure:"refresh_expiration"` // Refresh token expiration
	Issuer            string        `mapstructure:"issuer"`             // Token issuer
	Audience          string        `mapstructure:"audience"`           // Token audience
	AuthHeader        string        `mapstructure:"auth_header"`        // Header name (default: Authorization)
	AuthScheme        string        `mapstructure:"auth_scheme"`        // Scheme (default: Bearer)
	SkipPaths         []string      `mapstructure:"skip_paths"`         // Paths that don't require auth
}

type RateLimitConfig struct {
	Enabled           bool          `mapstructure:"enabled"`             // Enable/disable rate limiting
	RequestsPerSecond int           `mapstructure:"requests_per_second"` // Global limit
	RequestsPerMinute int           `mapstructure:"requests_per_minute"` // Alternative limit
	Burst             int           `mapstructure:"burst"`               // Allow burst requests
	Window            time.Duration `mapstructure:"window"`              // Time window for rate limiting
	KeyPrefix         string        `mapstructure:"key_prefix"`          // Redis key prefix
	PerIP             bool          `mapstructure:"per_ip"`              // Rate limit by IP address
	PerAPIKey         bool          `mapstructure:"per_api_key"`         // Rate limit by API key
	WhitelistIPs      []string      `mapstructure:"whitelist_ips"`       // IPs with no rate limit
	BlacklistIPs      []string      `mapstructure:"blacklist_ips"`       // IPs that are blocked
}

type LoadBalancerConfig struct {
	Algorithm           string        `mapstructure:"algorithm"`             // round_robin, least_conn, random, ip_hash
	HealthCheckEnabled  bool          `mapstructure:"health_check_enabled"`  // Enable health checks
	HealthCheckPath     string        `mapstructure:"health_check_path"`     // Health check endpoint
	HealthCheckInterval time.Duration `mapstructure:"health_check_interval"` // Check interval
	HealthCheckTimeout  time.Duration `mapstructure:"health_check_timeout"`  // Check timeout
	HealthyThreshold    int           `mapstructure:"healthy_threshold"`     // Consecutive successes to mark healthy
	UnhealthyThreshold  int           `mapstructure:"unhealthy_threshold"`   // Consecutive failures to mark unhealthy
	MaxFails            int           `mapstructure:"max_fails"`             // Max fails before marking unhealthy
	FailTimeout         time.Duration `mapstructure:"fail_timeout"`          // Time to wait before retrying failed service
}

type LoggingConfig struct {
	Level      string            `mapstructure:"level"`       // debug, info, warn, error
	Format     string            `mapstructure:"format"`      // json, console
	Output     string            `mapstructure:"output"`      // stdout, stderr, file
	FilePath   string            `mapstructure:"file_path"`   // Log file path (if output=file)
	MaxSize    int               `mapstructure:"max_size"`    // Max log file size in MB
	MaxBackups int               `mapstructure:"max_backups"` // Max number of old log files
	MaxAge     int               `mapstructure:"max_age"`     // Max days to retain old logs
	Compress   bool              `mapstructure:"compress"`    // Compress old logs
	Fields     map[string]string `mapstructure:"fields"`      // Additional fields to add to every log
}

type MetricsConfig struct {
	Enabled         bool   `mapstructure:"enabled"`          // Enable/disable metrics
	Path            string `mapstructure:"path"`             // Metrics endpoint path (default: /metrics)
	Port            int    `mapstructure:"port"`             // Separate port for metrics (optional)
	Namespace       string `mapstructure:"namespace"`        // Metrics namespace prefix
	Subsystem       string `mapstructure:"subsystem"`        // Metrics subsystem
	DisableDefaults bool   `mapstructure:"disable_defaults"` // Disable default Go metrics
}

type TracingConfig struct {
	Enabled            bool          `mapstructure:"enabled"`       // Enable/disable tracing
	Provider           string        `mapstructure:"provider"`      // jaeger, zipkin, otlp
	Endpoint           string        `mapstructure:"endpoint"`      // Collector endpoint URL
	SamplingRate       float64       `mapstructure:"sampling_rate"` // 0.0 to 1.0
	ServiceName        string        `mapstructure:"service_name"`  // Service name for traces
	Environment        string        `mapstructure:"environment"`   // Environment tag
	MaxExportBatchSize int           `mapstructure:"max_export_batch_size"`
	ExportTimeout      time.Duration `mapstructure:"export_timeout"`
}

type CircuitBreakerConfig struct {
	Enabled          bool          `mapstructure:"enabled"`           // Enable/disable circuit breaker
	MaxRequests      uint32        `mapstructure:"max_requests"`      // Max requests in half-open state
	Interval         time.Duration `mapstructure:"interval"`          // Time window for stats
	Timeout          time.Duration `mapstructure:"timeout"`           // Time to wait before transitioning to half-open
	FailureThreshold uint32        `mapstructure:"failure_threshold"` // Consecutive failures to open circuit
	SuccessThreshold uint32        `mapstructure:"success_threshold"` // Consecutive successes to close circuit
}

type CORSConfig struct {
	Enabled          bool     `mapstructure:"enabled"`           // Enable/disable CORS
	AllowedOrigins   []string `mapstructure:"allowed_origins"`   // Allowed origins
	AllowedMethods   []string `mapstructure:"allowed_methods"`   // Allowed HTTP methods
	AllowedHeaders   []string `mapstructure:"allowed_headers"`   // Allowed headers
	ExposedHeaders   []string `mapstructure:"exposed_headers"`   // Headers exposed to browser
	AllowCredentials bool     `mapstructure:"allow_credentials"` // Allow cookies/auth headers
	MaxAge           int      `mapstructure:"max_age"`           // Max age of preflight request
}

type RouteConfig struct {
	Path        string            `mapstructure:"path"`         // Route path (e.g., /api/users)
	Service     string            `mapstructure:"service"`      // Service name in Consul
	Methods     []string          `mapstructure:"methods"`      // Allowed HTTP methods
	StripPrefix bool              `mapstructure:"strip_prefix"` // Strip path prefix before proxying
	Headers     map[string]string `mapstructure:"headers"`      // Headers to add to request
	Timeout     time.Duration     `mapstructure:"timeout"`      // Request timeout
	Retries     int               `mapstructure:"retries"`      // Number of retry attempts
}

// Load configuration from Environment Variables and files

func LoadConfig(ConfigPath string) (*Config, error) {
	// set config file

	viper.set()
}
