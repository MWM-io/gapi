package server

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/mwm-io/gapi/config"
)

func TestAddDocHandlers(t *testing.T) {
	docPaths := []string{"/", "/oauth-receiver.html", "/openapi.json"}

	for name, test := range map[string]struct {
		enabled bool
		status  int
	}{
		"disabled": {enabled: false, status: http.StatusNotFound},
		"enabled":  {enabled: true, status: http.StatusOK},
	} {
		t.Run(name, func(t *testing.T) {
			previous := config.API_DOCS
			config.API_DOCS = test.enabled
			t.Cleanup(func() { config.API_DOCS = previous })

			r := NewMux()
			require.NoError(t, AddDocHandlers(r))

			for _, path := range docPaths {
				w := httptest.NewRecorder()
				r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
				require.Equal(t, test.status, w.Code, path)
			}
		})
	}
}
