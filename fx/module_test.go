package transfer_starter

import "testing"

func TestBuildModuleConfigDefaults(t *testing.T) {
	cfg := buildModuleConfig(nil)
	if !cfg.Enabled {
		t.Fatal("expected enabled by default")
	}
	if cfg.RoutePrefix != DefaultRoutePrefix {
		t.Fatalf("unexpected route prefix: %s", cfg.RoutePrefix)
	}
	if !cfg.AutoRegisterRoutes {
		t.Fatal("expected auto register routes by default")
	}
}

func TestBuildModuleConfigCustom(t *testing.T) {
	cfg := buildModuleConfig(map[string]any{
		"enabled":              false,
		"route_prefix":         "/files/transfer",
		"redis_key_prefix":     "app:upload:",
		"auto_register_routes": false,
	})
	if cfg.Enabled {
		t.Fatal("expected disabled")
	}
	if cfg.RoutePrefix != "/files/transfer" {
		t.Fatalf("unexpected route prefix: %s", cfg.RoutePrefix)
	}
	if cfg.RedisKeyPrefix != "app:upload:" {
		t.Fatalf("unexpected redis prefix: %s", cfg.RedisKeyPrefix)
	}
	if cfg.AutoRegisterRoutes {
		t.Fatal("expected auto register routes disabled")
	}
}
