// Package config loads pg_timetable Studio configuration from the environment.
package config

import (
	"os"
	"strconv"
	"time"
)

// Config holds the server's runtime configuration.
type Config struct {
	Addr         string        // HTTP listen address, e.g. ":8080"
	ControlDSN   string        // DSN of the control database hosting timetable_gui
	Secret       string        // secret used to derive the AES-256 key for stored DSNs
	SessionTTL   time.Duration // server-side session lifetime
	CookieSecure bool          // set the Secure flag on the session cookie (requires TLS)
	FrontendDist string        // optional: serve a frontend build from disk instead of embedded

	AdminEmail    string // optional: seed an initial admin on first run
	AdminPassword string // optional: password for the seeded initial admin

	// AI assistant — an OpenAI-compatible chat-completions gateway. When LLMKey
	// is empty the AI features are disabled and hidden in the UI.
	LLMBaseURL string // e.g. https://minimax-m3-vibe.prod.ai.cybertec.at/v1
	LLMModel   string // e.g. minimax-m3
	LLMKey     string // bearer token
}

// Load reads configuration from environment variables, applying defaults.
func Load() Config {
	return Config{
		Addr:          envOr("ADDR", ":8080"),
		ControlDSN:    os.Getenv("PGTT_GUI_CONTROL_DSN"),
		Secret:        os.Getenv("PGTT_GUI_SECRET"),
		SessionTTL:    time.Duration(envInt("AUTH_SESSION_TTL_HOURS", 12)) * time.Hour,
		CookieSecure:  envBool("AUTH_COOKIE_SECURE", false),
		FrontendDist:  os.Getenv("FRONTEND_DIST"),
		AdminEmail:    os.Getenv("PGTT_GUI_ADMIN_EMAIL"),
		AdminPassword: os.Getenv("PGTT_GUI_ADMIN_PASSWORD"),

		LLMBaseURL: envOr("PGTT_GUI_LLM_BASE_URL", "https://minimax-m3-vibe.prod.ai.cybertec.at/v1"),
		LLMModel:   envOr("PGTT_GUI_LLM_MODEL", "minimax-m3"),
		LLMKey:     envOr("PGTT_GUI_LLM_KEY", os.Getenv("CYBERTEC_LLM_KEY")),
	}
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func envBool(key string, def bool) bool {
	switch os.Getenv(key) {
	case "1", "true", "TRUE", "yes":
		return true
	case "0", "false", "FALSE", "no":
		return false
	default:
		return def
	}
}

func envInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return n
		}
	}
	return def
}
