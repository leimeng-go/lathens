package integration

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"athens/cmd/proxy/actions"
	"athens/pkg/config"
	"athens/pkg/log"

	"github.com/gorilla/mux"
	"github.com/sirupsen/logrus"
)

// skipIfNoMongoDB skips the test if MongoDB connection is not configured.
func skipIfNoMongoDB(t *testing.T) {
	t.Helper()
	if os.Getenv("ATHENS_MONGO_URL") == "" {
		t.Skip("skipping: ATHENS_MONGO_URL not set (integration test requires MongoDB)")
	}
}

// setupTestApp creates a test HTTP server with the application.
// Requires MongoDB connection via ATHENS_MONGO_URL environment variable.
func setupTestApp(t *testing.T) (*httptest.Server, func()) {
	t.Helper()
	skipIfNoMongoDB(t)

	logger := log.New("none", logrus.DebugLevel, "plain")

	conf := &config.Config{
		GoBinary:        "go",
		GoGetDir:        t.TempDir(),
		GoBinaryEnvVars: []string{"GOPROXY=direct"},
		StorageType:     "mongo",
		IndexType:       "memory",
		LogLevel:        "debug",
		LogFormat:       "plain",
		CloudRuntime:    "none",
		NetworkMode:     "async",
		DownloadMode:    "sync",
		TimeoutConf:     config.TimeoutConf{Timeout: 10},
		ProtocolWorkers: 1,
		Storage: &config.Storage{
			Mongo: &config.MongoConfig{
				URL:                  os.Getenv("ATHENS_MONGO_URL"),
				DefaultDBName:        "athens_test",
				DefaultCollectionName: "modules_test",
			},
		},
	}

	r := mux.NewRouter()
	handler, cleanup, err := actions.App(logger, conf, r)
	if err != nil {
		t.Fatalf("failed to setup app: %v", err)
	}

	srv := httptest.NewServer(handler)
	return srv, func() {
		srv.Close()
		cleanup()
	}
}

// TestHealthzEndpoint tests the health check endpoint.
func TestHealthzEndpoint(t *testing.T) {
	srv, cleanup := setupTestApp(t)
	defer cleanup()

	resp, err := http.Get(srv.URL + "/api/healthz")
	if err != nil {
		t.Fatalf("failed to get healthz: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}

	ct := resp.Header.Get("Content-Type")
	if ct != "application/json; charset=utf-8" {
		t.Errorf("expected content-type application/json; charset=utf-8, got %s", ct)
	}
}

// TestVersionEndpoint tests the version endpoint.
func TestVersionEndpoint(t *testing.T) {
	srv, cleanup := setupTestApp(t)
	defer cleanup()

	resp, err := http.Get(srv.URL + "/api/version")
	if err != nil {
		t.Fatalf("failed to get version: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}
}

// TestReadyzEndpoint tests the readiness probe endpoint.
func TestReadyzEndpoint(t *testing.T) {
	srv, cleanup := setupTestApp(t)
	defer cleanup()

	resp, err := http.Get(srv.URL + "/api/readyz")
	if err != nil {
		t.Fatalf("failed to get readyz: %v", err)
	}
	defer resp.Body.Close()

	// Should return 200 when storage is ready
	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status 200 (ready), got %d", resp.StatusCode)
	}
}

// TestRobotsEndpoint tests the robots.txt endpoint.
func TestRobotsEndpoint(t *testing.T) {
	srv, cleanup := setupTestApp(t)
	defer cleanup()

	resp, err := http.Get(srv.URL + "/api/robots.txt")
	if err != nil {
		t.Fatalf("failed to get robots.txt: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}
}

// TestNotFoundEndpoint tests that unknown routes return 404.
func TestNotFoundEndpoint(t *testing.T) {
	srv, cleanup := setupTestApp(t)
	defer cleanup()

	resp, err := http.Get(srv.URL + "/api/nonexistent")
	if err != nil {
		t.Fatalf("failed to get nonexistent: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", resp.StatusCode)
	}
}

// TestMiddlewareChain tests that middleware is properly applied.
func TestMiddlewareChain(t *testing.T) {
	srv, cleanup := setupTestApp(t)
	defer cleanup()

	// Verify that Content-Type middleware is applied
	resp, err := http.Get(srv.URL + "/api/healthz")
	if err != nil {
		t.Fatalf("failed to request: %v", err)
	}
	defer resp.Body.Close()

	// Check Content-Type header is set by middleware
	ct := resp.Header.Get("Content-Type")
	if ct == "" {
		t.Error("expected Content-Type header to be set by middleware")
	}
}
