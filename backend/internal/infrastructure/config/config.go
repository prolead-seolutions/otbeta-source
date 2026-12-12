package config

import (
	"bufio"
	"os"
	"strings"
)

// Config holds runtime configuration for the CDI backend server.
type Config struct {
	Port           string
	DBDriver       string // "sqlite" or "postgres"
	DBDSN          string
	AllowedOrigins string
	AuthMode       string // "optional" (local dev) or "enforced" (production RBAC JWT)
	JWTSecret      string
	OIDCIssuer        string
	OIDCAudience      string
	PHIRetentionDays  string
	AIProvider     string // "offline", "gemini", "openai", "ollama"
	AIApiKey       string
	AIModel        string
	AIBaseURL      string
}

// Load reads configuration from .env (if present) and environment variables with sensible local defaults.
func Load() Config {
	loadDotEnv(".env")
	return Config{
		Port:           getEnv("CDI_PORT", "6250"),
		DBDriver:       getEnv("CDI_DB_DRIVER", "sqlite"),
		DBDSN:          getEnv("CDI_DB_DSN", "cdi_platform.db"),
		AllowedOrigins: getEnv("CDI_CORS_ORIGINS", "http://localhost:4200"),
		AuthMode:       getEnv("CDI_AUTH_MODE", "optional"),
		JWTSecret:      getEnv("CDI_JWT_SECRET", "otbeta-dev-cdi-jwt-secret-change-in-prod"),
		OIDCIssuer:       getEnv("CDI_OIDC_ISSUER", ""),
		OIDCAudience:     getEnv("CDI_OIDC_AUDIENCE", ""),
		PHIRetentionDays: getEnv("CDI_PHI_RETENTION_DAYS", "2190"),
		AIProvider:     getEnv("CDI_AI_PROVIDER", "offline"),
		AIApiKey:       getEnv("CDI_AI_API_KEY", ""),
		AIModel:        getEnv("CDI_AI_MODEL", ""),
		AIBaseURL:      getEnv("CDI_AI_BASE_URL", ""),
	}
}

// loadDotEnv parses key=value pairs from path and sets unset environment variables.
func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.TrimSpace(val)
		if len(val) >= 2 && ((val[0] == '"' && val[len(val)-1] == '"') || (val[0] == '\'' && val[len(val)-1] == '\'')) {
			val = val[1 : len(val)-1]
		}
		if key != "" && os.Getenv(key) == "" {
			_ = os.Setenv(key, val)
		}
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
