package config

import (
	"log"
	"os"
	"strings"
)

// AppConfig holds centralized 12-Factor environment configuration.
type AppConfig struct {
	Port                    string
	AppEnv                  string
	AppMode                 string
	AppTimezone             string
	RabbitURL               string
	Database                DatabaseConfig
	SatuSehat               SatuSehatConfig
	SatuSehatUseMock        bool
	SatuSehatOrgURI         string
	SatuSehatOrgID          string
	GeminiAPIKey            string
	AIServiceURL            string
	AIAPIKey                string
	AIUseMock               bool
	EncryptionKey           string
	JWTSecret               string
	WebAuthnRPID            string
	WebAuthnOrigin          string
	WebAuthnUseMock         bool
	RedisHost               string
	RedisPort               string
	RedisPassword           string
	CorsAllowedOrigins      string
	BpjsUseMock             bool
	BpjsConsID              string
	BpjsSecretKey           string
	BpjsUserKey             string
	BpjsBaseURL             string
	SipnapUseMock           bool
	SipnapBaseURL           string
	SipnapAPIKey            string
	PaymentGatewayUseMock   bool
	PaymentGatewayBaseURL   string
	PaymentGatewayServerKey string
	AttendanceUseMock       bool
	AttendanceMaxRadius     float64
	InitAdminEmail          string
	InitAdminPassword       string
	DefaultSeedPassword     string
}

type DatabaseConfig struct {
	DSN          string
	MaxIdleConns string
	MaxOpenConns string
	MaxLifetime  string
	MaxIdleTime  string
}

type SatuSehatConfig struct {
	ClientID     string
	ClientSecret string
	AuthURL      string
	BaseURL      string
}

func getEnvOrDefault(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists && value != "" {
		return value
	}
	return fallback
}

func getEnvBoolOrDefault(key string, fallback bool) bool {
	if val, exists := os.LookupEnv(key); exists {
		lower := strings.ToLower(strings.TrimSpace(val))
		return lower == "true" || lower == "1" || lower == "yes"
	}
	return fallback
}

func LoadConfig() *AppConfig {
	cfg := &AppConfig{
		Port:        getEnvOrDefault("PORT", "8080"),
		AppEnv:      getEnvOrDefault("APP_ENV", "development"),
		AppMode:     getEnvOrDefault("APP_MODE", "simrs"),
		AppTimezone: getEnvOrDefault("APP_TIMEZONE", "Asia/Jakarta"),
		RabbitURL:   getEnvOrDefault("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"),
		Database: DatabaseConfig{
			DSN:          os.Getenv("DB_DSN"),
			MaxIdleConns: os.Getenv("DB_MAX_IDLE_CONNS"),
			MaxOpenConns: os.Getenv("DB_MAX_OPEN_CONNS"),
			MaxLifetime:  os.Getenv("DB_CONN_MAX_LIFETIME"),
			MaxIdleTime:  os.Getenv("DB_CONN_MAX_IDLE_TIME"),
		},
		SatuSehat: SatuSehatConfig{
			ClientID:     strings.TrimSpace(os.Getenv("SATUSEHAT_CLIENT_ID")),
			ClientSecret: strings.TrimSpace(os.Getenv("SATUSEHAT_CLIENT_SECRET")),
			AuthURL:      strings.TrimSpace(os.Getenv("SATUSEHAT_AUTH_URL")),
			BaseURL:      strings.TrimSpace(os.Getenv("SATUSEHAT_BASE_URL")),
		},
		SatuSehatUseMock:        getEnvBoolOrDefault("SATUSEHAT_USE_MOCK", true),
		SatuSehatOrgURI:         getEnvOrDefault("SATUSEHAT_ORG_URI", "https://fhir.kemkes.go.id/id/organization"),
		SatuSehatOrgID:          getEnvOrDefault("SATUSEHAT_ORG_ID", "10000004"),
		GeminiAPIKey:            strings.TrimSpace(os.Getenv("GEMINI_API_KEY")),
		AIServiceURL:            strings.TrimSpace(os.Getenv("AI_SERVICE_URL")),
		AIAPIKey:                strings.TrimSpace(os.Getenv("AI_API_KEY")),
		AIUseMock:               getEnvBoolOrDefault("AI_USE_MOCK", true),
		EncryptionKey:           strings.TrimSpace(os.Getenv("ENCRYPTION_KEY")),
		JWTSecret:               strings.TrimSpace(os.Getenv("JWT_SECRET")),
		WebAuthnRPID:            getEnvOrDefault("WEBAUTHN_RPID", "localhost"),
		WebAuthnOrigin:          getEnvOrDefault("WEBAUTHN_ORIGIN", "http://localhost:5173"),
		WebAuthnUseMock:         getEnvBoolOrDefault("WEBAUTHN_USE_MOCK", true),
		RedisHost:               getEnvOrDefault("REDIS_HOST", "localhost"),
		RedisPort:               getEnvOrDefault("REDIS_PORT", "6379"),
		RedisPassword:           getEnvOrDefault("REDIS_PASSWORD", ""),
		CorsAllowedOrigins:      getEnvOrDefault("CORS_ALLOWED_ORIGINS", "http://localhost:5173"),
		BpjsUseMock:             getEnvBoolOrDefault("BPJS_USE_MOCK", true),
		BpjsConsID:              strings.TrimSpace(os.Getenv("BPJS_CONS_ID")),
		BpjsSecretKey:           strings.TrimSpace(os.Getenv("BPJS_SECRET_KEY")),
		BpjsUserKey:             strings.TrimSpace(os.Getenv("BPJS_USER_KEY")),
		BpjsBaseURL:             getEnvOrDefault("BPJS_BASE_URL", "https://apijkn-dev.bpjs-kesehatan.go.id/vclaim-rest-dev"),
		SipnapUseMock:           getEnvBoolOrDefault("SIPNAP_USE_MOCK", true),
		SipnapBaseURL:           getEnvOrDefault("SIPNAP_BASE_URL", "https://sipnap.kemkes.go.id/api/v1"),
		SipnapAPIKey:            strings.TrimSpace(os.Getenv("SIPNAP_API_KEY")),
		PaymentGatewayUseMock:   getEnvBoolOrDefault("PAYMENT_GATEWAY_USE_MOCK", true),
		PaymentGatewayBaseURL:   getEnvOrDefault("PAYMENT_GATEWAY_BASE_URL", "https://api.sandbox.midtrans.com/v2"),
		PaymentGatewayServerKey: strings.TrimSpace(os.Getenv("PAYMENT_GATEWAY_SERVER_KEY")),
		AttendanceUseMock:       getEnvBoolOrDefault("ATTENDANCE_USE_MOCK", true),
		AttendanceMaxRadius:     150.0,
		InitAdminEmail:          getEnvOrDefault("INIT_ADMIN_EMAIL", "admin@example.com"),
		InitAdminPassword:       getEnvOrDefault("INIT_ADMIN_PASSWORD", "CHANGE_ME_STRONG_PASSWORD"),
		DefaultSeedPassword:     getEnvOrDefault("DEFAULT_SEED_PASSWORD", "CHANGE_ME_SEED_PASSWORD"),
	}

	if len(cfg.EncryptionKey) != 32 {
		log.Fatal("[FATAL] ENCRYPTION_KEY must be set in .env and be exactly 32 characters")
	}
	if cfg.JWTSecret == "" {
		log.Fatal("[FATAL] JWT_SECRET must be set in .env")
	}

	if cfg.AppEnv == "production" && !cfg.SatuSehatUseMock {
		if cfg.SatuSehat.ClientID == "" || cfg.SatuSehat.ClientSecret == "" {
			log.Fatal("[FATAL] SATUSEHAT_CLIENT_ID and SATUSEHAT_CLIENT_SECRET are required in production")
		}
		if cfg.SatuSehat.AuthURL == "" || cfg.SatuSehat.BaseURL == "" {
			log.Fatal("[FATAL] SATUSEHAT_AUTH_URL and SATUSEHAT_BASE_URL are required in production")
		}
	}

	if cfg.AppEnv == "production" || cfg.AppEnv == "prod" {
		if cfg.PaymentGatewayUseMock {
			log.Fatal("[FATAL SECURITY] PAYMENT_GATEWAY_USE_MOCK cannot be enabled in production")
		}
		if cfg.BpjsUseMock {
			log.Fatal("[FATAL SECURITY] BPJS_USE_MOCK cannot be enabled in production")
		}
		if cfg.SipnapUseMock {
			log.Fatal("[FATAL SECURITY] SIPNAP_USE_MOCK cannot be enabled in production")
		}
	}

	return cfg
}
