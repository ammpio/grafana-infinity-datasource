package models

import (
	"net/url"
	"os"
	"strings"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
)

const (
	EnvGrafanaBrand    = "GF_PLUGIN_GRAFANA_BRAND"
	EnvDataAPIProxyURL = "GF_PLUGIN_DATA_API_PROXY_URL"
)

type InstanceBrand struct {
	Name        string
	ProxyOrigin string
}

func LoadInstanceBrand() InstanceBrand {
	name, proxyURL := os.Getenv(EnvGrafanaBrand), os.Getenv(EnvDataAPIProxyURL)
	if name == "" && proxyURL == "" {
		return InstanceBrand{}
	}
	if name != "ammp" && name != "elum" {
		backend.Logger.Warn("grafana brand will not be sent: brand must be ammp or elum", "variable", EnvGrafanaBrand)
		return InstanceBrand{}
	}
	u, err := url.Parse(proxyURL)
	if err != nil || origin(u) == "" {
		backend.Logger.Warn("grafana brand will not be sent: proxy must be an absolute http(s) URL", "variable", EnvDataAPIProxyURL)
		return InstanceBrand{}
	}
	return InstanceBrand{Name: name, ProxyOrigin: origin(u)}
}

func (b InstanceBrand) AppliesTo(u *url.URL) bool {
	return b.Name != "" && b.ProxyOrigin != "" && origin(u) == b.ProxyOrigin
}

func origin(u *url.URL) string {
	if u == nil || u.Hostname() == "" {
		return ""
	}
	port := u.Port()
	switch u.Scheme {
	case "http":
		if port == "" {
			port = "80"
		}
	case "https":
		if port == "" {
			port = "443"
		}
	default:
		return ""
	}
	return u.Scheme + "://" + strings.ToLower(u.Hostname()) + ":" + port
}
