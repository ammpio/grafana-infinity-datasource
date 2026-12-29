package infinity_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/yesoreyeram/grafana-infinity-datasource/pkg/infinity"
	"github.com/yesoreyeram/grafana-infinity-datasource/pkg/models"
	querySrv "github.com/yesoreyeram/grafana-infinity-datasource/pkg/query"
)

const brandHeader = "X-Grafana-Brand"

type brandServer struct {
	*httptest.Server
	brands     [][]string
	redirectTo string
}

func newBrandServer(t *testing.T) *brandServer {
	t.Helper()
	s := &brandServer{}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.brands = append(s.brands, r.Header.Values(brandHeader))
		if s.redirectTo != "" && r.URL.Path == "/start" {
			http.Redirect(w, r, s.redirectTo, http.StatusFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"token","token_type":"bearer"}`))
	}))
	t.Cleanup(s.Close)
	return s
}

func settingsFor(t *testing.T, brand string, proxy *brandServer) models.InfinitySettings {
	t.Helper()
	t.Setenv(models.EnvGrafanaBrand, brand)
	t.Setenv(models.EnvDataAPIProxyURL, proxy.URL)
	return models.InfinitySettings{TimeoutInSeconds: 5, InstanceBrand: models.LoadInstanceBrand()}
}

func fetch(t *testing.T, settings models.InfinitySettings, query querySrv.Query) {
	t.Helper()
	client, err := infinity.NewClient(settings)
	require.NoError(t, err)
	query.Type = querySrv.QueryTypeJSON
	_, status, _, err := client.GetResults(query, map[string]string{})
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, status)
}

func withConflictingBrand(settings *models.InfinitySettings, query *querySrv.Query) {
	settings.CustomHeaders = map[string]string{"x-grafana-brand": "from-datasource"}
	query.URLOptions.Headers = []querySrv.URLOptionKeyValuePair{{Key: brandHeader, Value: "from-query"}}
}

func TestBrand_SentOnceToProxy(t *testing.T) {
	for _, brand := range []string{"ammp", "elum"} {
		for _, method := range []string{http.MethodGet, http.MethodPost} {
			t.Run(brand+" "+method, func(t *testing.T) {
				proxy := newBrandServer(t)
				settings := settingsFor(t, brand, proxy)
				query := querySrv.Query{URL: proxy.URL, URLOptions: querySrv.URLOptions{Method: method}}
				fetch(t, settings, query)
				withConflictingBrand(&settings, &query)
				fetch(t, settings, query)
				assert.Equal(t, [][]string{{brand}, {brand}}, proxy.brands)
			})
		}
	}
}

func TestBrand_NotConfiguredKeepsRequestUnchanged(t *testing.T) {
	for _, brand := range []string{"", "other"} {
		t.Run("brand="+brand, func(t *testing.T) {
			proxy := newBrandServer(t)
			settings := settingsFor(t, brand, proxy)
			query := querySrv.Query{URL: proxy.URL}
			fetch(t, settings, query)
			withConflictingBrand(&settings, &query)
			fetch(t, settings, query)
			assert.Equal(t, [][]string{nil, {"from-datasource", "from-query"}}, proxy.brands)
		})
	}
}

func TestBrand_NotSentToOtherOrigins(t *testing.T) {
	proxy, other := newBrandServer(t), newBrandServer(t)
	fetch(t, settingsFor(t, "ammp", proxy), querySrv.Query{URL: other.URL})
	assert.Equal(t, [][]string{nil}, other.brands)
}

func TestBrand_Redirects(t *testing.T) {
	auth := map[string]func(*models.InfinitySettings, *brandServer){
		"no auth": func(*models.InfinitySettings, *brandServer) {},
		"aws": func(s *models.InfinitySettings, _ *brandServer) {
			s.AuthenticationMethod = models.AuthenticationMethodAWS
			s.AWSAccessKey, s.AWSSecretKey = "key", "secret"
		},
		"oauth2": func(s *models.InfinitySettings, token *brandServer) {
			s.AuthenticationMethod = models.AuthenticationMethodOAuth
			s.OAuth2Settings = models.OAuth2Settings{OAuth2Type: models.AuthOAuthTypeClientCredentials, TokenURL: token.URL}
		},
	}
	for name, configure := range auth {
		t.Run(name, func(t *testing.T) {
			setup := func(t *testing.T) (proxy, other *brandServer, settings models.InfinitySettings) {
				proxy, other = newBrandServer(t), newBrandServer(t)
				settings = settingsFor(t, "elum", proxy)
				configure(&settings, newBrandServer(t))
				return proxy, other, settings
			}
			t.Run("dropped when leaving the proxy", func(t *testing.T) {
				proxy, other, settings := setup(t)
				proxy.redirectTo = other.URL + "/end"
				fetch(t, settings, querySrv.Query{URL: proxy.URL + "/start"})
				assert.Equal(t, [][]string{{"elum"}}, proxy.brands)
				assert.Equal(t, [][]string{nil}, other.brands)
			})
			t.Run("kept within the proxy", func(t *testing.T) {
				proxy, _, settings := setup(t)
				proxy.redirectTo = "/end"
				fetch(t, settings, querySrv.Query{URL: proxy.URL + "/start"})
				assert.Equal(t, [][]string{{"elum"}, {"elum"}}, proxy.brands)
			})
			t.Run("set when arriving at the proxy", func(t *testing.T) {
				proxy, other, settings := setup(t)
				other.redirectTo = proxy.URL + "/end"
				fetch(t, settings, querySrv.Query{URL: other.URL + "/start"})
				assert.Equal(t, [][]string{nil}, other.brands)
				assert.Equal(t, [][]string{{"elum"}}, proxy.brands)
			})
		})
	}
}

func TestBrand_RedirectLimitIsKept(t *testing.T) {
	proxy := newBrandServer(t)
	proxy.redirectTo = "/start"
	client, err := infinity.NewClient(settingsFor(t, "ammp", proxy))
	require.NoError(t, err)
	_, _, _, err = client.GetResults(querySrv.Query{URL: proxy.URL + "/start"}, map[string]string{})
	require.Error(t, err)
	assert.Len(t, proxy.brands, 10)
}
