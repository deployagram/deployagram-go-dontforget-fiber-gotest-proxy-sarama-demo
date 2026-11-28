package dontforget_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/deployagram/deployagram-go-dontforget-fiber-gotest-proxy-sarama-demo/dontforget"
	"github.com/stretchr/testify/require"
)

func TestHealth(t *testing.T) {
	t.Run("reportsThatTheConsumerIsUp", func(t *testing.T) {
		server := givenDontForgetIsServing(t)

		response := whenHealthIsRequested(t, server.URL)

		thenTheResponseIsOK(t, response)
	})
}

func givenDontForgetIsServing(t *testing.T) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(dontforget.NewHandler())
	t.Cleanup(server.Close)
	return server
}

func whenHealthIsRequested(t *testing.T, baseURL string) *http.Response {
	t.Helper()
	resp, err := http.Get(baseURL + "/DontForget/health")
	require.NoError(t, err)
	t.Cleanup(func() { resp.Body.Close() })
	return resp
}

func thenTheResponseIsOK(t *testing.T, response *http.Response) {
	t.Helper()
	require.Equal(t, http.StatusOK, response.StatusCode)
	body, err := io.ReadAll(response.Body)
	require.NoError(t, err)
	var status map[string]string
	require.NoError(t, json.Unmarshal(body, &status))
	require.Equal(t, "ok", status["status"])
}
