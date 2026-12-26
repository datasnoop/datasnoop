package access_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/datasnoop/datasnoop/apps/api/internal/platform/access"
)

func TestRequireToken(t *testing.T) {
	const secret = "stored telemetry"
	handler := access.RequireToken("query-token", http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		_, _ = writer.Write([]byte(secret))
	}))
	for name, test := range map[string]struct {
		authorization []string
		allowed       bool
	}{
		"valid token":              {[]string{"Bearer query-token"}, true},
		"case-insensitive scheme":  {[]string{"bearer query-token"}, true},
		"no header":                {nil, false},
		"empty header":             {[]string{""}, false},
		"scheme only":              {[]string{"Bearer"}, false},
		"empty token":              {[]string{"Bearer "}, false},
		"wrong token":              {[]string{"Bearer ingestion-token"}, false},
		"token prefix":             {[]string{"Bearer query"}, false},
		"token with extra content": {[]string{"Bearer query-token extra"}, false},
		"other scheme":             {[]string{"Basic query-token"}, false},
		"token without scheme":     {[]string{"query-token"}, false},
		"repeated header":          {[]string{"Bearer query-token", "Bearer query-token"}, false},
	} {
		t.Run(name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/graphql", nil)
			for _, value := range test.authorization {
				request.Header.Add("Authorization", value)
			}
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			if test.allowed {
				if response.Code != http.StatusOK || response.Body.String() != secret {
					t.Fatalf("status=%d body=%q", response.Code, response.Body.String())
				}
				return
			}
			if response.Code != http.StatusUnauthorized || response.Header().Get("WWW-Authenticate") != "Bearer" || strings.Contains(response.Body.String(), secret) {
				t.Fatalf("status=%d headers=%v body=%q", response.Code, response.Header(), response.Body.String())
			}
		})
	}
}
