package infinity

import (
	"errors"
	"net/http"

	"github.com/yesoreyeram/grafana-infinity-datasource/pkg/models"
)

const maxRedirects = 10

func SetGrafanaBrandHeader(settings models.InfinitySettings, req *http.Request) *http.Request {
	if settings.InstanceBrand.AppliesTo(req.URL) {
		req.Header.Set(headerKeyGrafanaBrand, settings.InstanceBrand.Name)
	}
	return req
}

func checkRedirect(brand models.InstanceBrand) func(*http.Request, []*http.Request) error {
	return func(req *http.Request, via []*http.Request) error {
		if len(via) >= maxRedirects {
			return errors.New("stopped after 10 redirects")
		}
		if brand.AppliesTo(req.URL) {
			req.Header.Set(headerKeyGrafanaBrand, brand.Name)
		} else if brand.AppliesTo(via[0].URL) {
			req.Header.Del(headerKeyGrafanaBrand)
		}
		return nil
	}
}
