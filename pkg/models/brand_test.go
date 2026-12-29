package models_test

import (
	"net/url"
	"testing"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/yesoreyeram/grafana-infinity-datasource/pkg/models"
)

func TestLoadSettings_InstanceBrand(t *testing.T) {
	const proxy = "https://proxy.test/data-api"
	want := func(name string) models.InstanceBrand {
		return models.InstanceBrand{Name: name, ProxyOrigin: "https://proxy.test:443"}
	}
	tests := []struct {
		name, brand, proxyURL string
		want                  models.InstanceBrand
	}{
		{"ammp", "ammp", proxy, want("ammp")},
		{"elum", "elum", proxy, want("elum")},
		{"nothing configured", "", "", models.InstanceBrand{}},
		{"unset brand", "", proxy, models.InstanceBrand{}},
		{"unknown brand", "other", proxy, models.InstanceBrand{}},
		{"wrong case", "AMMP", proxy, models.InstanceBrand{}},
		{"unset proxy", "ammp", "", models.InstanceBrand{}},
		{"proxy without scheme", "ammp", "proxy.test", models.InstanceBrand{}},
		{"unsupported scheme", "ammp", "ftp://proxy.test", models.InstanceBrand{}},
		{"malformed proxy", "ammp", "https://proxy.test:bad", models.InstanceBrand{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv(models.EnvGrafanaBrand, tt.brand)
			t.Setenv(models.EnvDataAPIProxyURL, tt.proxyURL)
			settings, err := models.LoadSettings(backend.DataSourceInstanceSettings{})
			require.NoError(t, err)
			assert.Equal(t, tt.want, settings.InstanceBrand)
		})
	}
}

func TestInstanceBrand_AppliesTo(t *testing.T) {
	brand := models.InstanceBrand{Name: "ammp", ProxyOrigin: "https://proxy.test:443"}
	tests := map[string]bool{
		"https://proxy.test/v1":          true,
		"https://PROXY.test:443/v1":      true,
		"http://proxy.test/v1":           false,
		"https://proxy.test:8443/v1":     false,
		"https://proxy.test.evil.com/v1": false,
		"https://proxy.test@evil.com/v1": false,
		"https://sub.proxy.test/v1":      false,
		"/v1":                            false,
	}
	for raw, want := range tests {
		t.Run(raw, func(t *testing.T) {
			u, err := url.Parse(raw)
			require.NoError(t, err)
			assert.Equal(t, want, brand.AppliesTo(u))
			assert.False(t, models.InstanceBrand{}.AppliesTo(u))
		})
	}
}
