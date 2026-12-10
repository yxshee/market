package config

import (
	"strings"
	"testing"
)

func TestLoadUsesLocalSecretsInDevelopment(t *testing.T) {
	for _, env := range []string{"development", "test"} {
		t.Run(env, func(t *testing.T) {
			t.Setenv("API_ENV", env)
			t.Setenv("API_JWT_SECRET", "")
			t.Setenv("API_STRIPE_WEBHOOK_SECRET", "")
			cfg := Load()
			if cfg.JWTSecret == "" || cfg.StripeWebhookSecret == "" {
				t.Fatalf("expected development secret fallbacks for %s", env)
			}
			if err := cfg.Validate(); err != nil {
				t.Fatalf("Validate() = %v; want nil", err)
			}
		})
	}
}

func TestValidateFailsClosedOutsideDevelopment(t *testing.T) {
	t.Setenv("API_ENV", "production")
	t.Setenv("API_JWT_SECRET", "")
	t.Setenv("API_STRIPE_WEBHOOK_SECRET", "")
	cfg := Load()
	if cfg.JWTSecret != "" || cfg.StripeWebhookSecret != "" {
		t.Fatal("development secrets must not apply in production")
	}
	err := cfg.Validate()
	if err == nil {
		t.Fatal("Validate() = nil; want error for missing secrets")
	}
	for _, key := range []string{"API_JWT_SECRET", "API_STRIPE_WEBHOOK_SECRET"} {
		if !strings.Contains(err.Error(), key) {
			t.Fatalf("error %q does not mention %s", err, key)
		}
	}
}

func TestValidatePassesWithProductionSecrets(t *testing.T) {
	t.Setenv("API_ENV", "production")
	t.Setenv("API_JWT_SECRET", "jwt-secret-from-env")
	t.Setenv("API_STRIPE_WEBHOOK_SECRET", "whsec-from-env")
	if err := Load().Validate(); err != nil {
		t.Fatalf("Validate() = %v; want nil", err)
	}
}
