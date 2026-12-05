package rawg

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParentPlatformPages(t *testing.T) {
	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "/api/platforms/lists/parents", r.URL.Path)
				assert.Equal(t, "test key", r.URL.Query().Get("key"))
				assert.Equal(t, http.MethodGet, r.Method)
				assert.Equal(t, "application/json", r.Header.Get("Accept"))

				if r.URL.Query().Get("page") == "2" {
					w.Write([]byte(`{"count":2,"next":null,"results":[{"name":"Nintendo"}]}`))
					return
				}

				w.Write([]byte(`{"count":2,"next":"?page=2","results":[{"name":"Xbox"}]}`))
			},
		),
	)

	defer server.Close()

	data, err := NewClient(server.URL+"/api/", "test key").GetParentPlatforms(context.Background())
	require.NoError(t, err)
	require.Len(t, data.Results, 2)
	assert.Equal(t, "Nintendo", data.Results[1].Name)
	assert.Equal(t, 2, data.Count)
}

func TestRAWGFailures(t *testing.T) {
	for _, tt := range []struct {
		name, body, want string
		status           int
	}{
		{
			"upstream_status",
			"",
			"HTTP status 503",
			503,
		},
		{
			"invalid_json",
			"{",
			"decode RAWG response",
			200,
		},
		{
			"external_next",
			`{"next":"https://example.test/platforms/lists/parents"}`,
			"invalid RAWG pagination URL",
			200,
		},
		{
			"cycle",
			`{"next":"?key=test-key"}`,
			"repeated RAWG pagination URL",
			200,
		},
		{
			"redirect",
			"",
			"HTTP status 302",
			302,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(
				http.HandlerFunc(
					func(w http.ResponseWriter, r *http.Request) {
						w.Header().Set("Location", "https://example.test")
						w.WriteHeader(tt.status)
						w.Write([]byte(tt.body))
					},
				),
			)

			defer server.Close()

			_, err := NewClient(server.URL, "test-key").GetParentPlatforms(context.Background())
			require.ErrorContains(t, err, tt.want)
			require.NotContains(t, err.Error(), "test-key")
		})
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := NewClient("http://127.0.0.1:1", "test-key").GetParentPlatforms(ctx)
	require.ErrorContains(t, err, "failed to connect")
}
