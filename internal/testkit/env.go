package testkit

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/joho/godotenv"

	"slogger/internal/config"
	"slogger/internal/platform/clickhouse"
	"slogger/internal/platform/mongodb"
	"slogger/internal/platform/mysql"
	"slogger/internal/platform/rabbitmq"
)

var (
	uniqueSeq atomic.Uint64
	httpMu    sync.Mutex
)

var expectedTestingEnv = map[string]string{
	"MYSQL_HOST":          "test-mysql",
	"MYSQL_DATABASE":      "slogger_test",
	"MONGODB_HOST":        "test-mongo",
	"MONGODB_DB_TRACES":   "traces_test",
	"CLICKHOUSE_URL":      "http://test-clickhouse:8123",
	"CLICKHOUSE_DATABASE": "slogger_test",
	"RABBITMQ_HOST":       "test-rabbitmq",
}

type Env struct {
	t *testing.T

	mysqlConn      *mysql.Connection
	mongodbConn    *mongodb.Connection
	clickhouseConn *clickhouse.Connection
	rabbitmqConn   *rabbitmq.Connection
}

// New loads .env.testing, verifies that all storage targets point to
// isolated test services, and registers automatic cleanup for opened connections.
func New(t *testing.T) *Env {
	t.Helper()

	LoadTestingEnv(t)

	if err := AssertIsolated(); err != nil {
		t.Fatal(err)
	}

	env := &Env{t: t}

	t.Cleanup(func() {
		if env.mysqlConn != nil {
			_ = env.mysqlConn.Close()
		}

		if env.mongodbConn != nil {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()

			_ = env.mongodbConn.Close(ctx)
		}

		if env.rabbitmqConn != nil {
			_ = env.rabbitmqConn.Close()
		}
	})

	return env
}

// LoadTestingEnv overlays .env.testing onto the process environment so
// working .env values cannot leak into tests.
func LoadTestingEnv(t *testing.T) {
	t.Helper()

	root, err := findModuleRoot()

	if err != nil {
		t.Fatalf("failed to locate go.mod: %v", err)
	}

	envPath := filepath.Join(root, ".env.testing")

	if err := godotenv.Overload(envPath); err != nil {
		t.Fatalf("failed to load %s: %v", envPath, err)
	}
}

// AssertIsolated verifies that environment variables point exclusively to isolated test
// databases before any repository or driver opens a connection.
func AssertIsolated() error {
	for key, expected := range expectedTestingEnv {
		if actual := os.Getenv(key); actual != expected {
			return fmt.Errorf("unsafe test configuration: %s=%q (expected %q)", key, actual, expected)
		}
	}

	return nil
}

func (e *Env) Mysql() *mysql.Connection {
	e.t.Helper()

	if e.mysqlConn == nil {
		maxConns, err := strconv.Atoi(os.Getenv("MYSQL_MAX_CONNECTIONS"))

		if err != nil || maxConns <= 0 {
			maxConns = 5
		}

		e.mysqlConn = mysql.New(
			os.Getenv("MYSQL_HOST"),
			os.Getenv("MYSQL_PORT"),
			os.Getenv("MYSQL_DATABASE"),
			os.Getenv("MYSQL_USERNAME"),
			os.Getenv("MYSQL_PASSWORD"),
			maxConns,
		)
	}

	return e.mysqlConn
}

func (e *Env) Mongodb() *mongodb.Connection {
	e.t.Helper()

	if e.mongodbConn == nil {
		e.mongodbConn = mongodb.New(
			os.Getenv("MONGODB_HOST"),
			os.Getenv("MONGODB_PORT"),
			os.Getenv("MONGODB_DB_TRACES"),
			os.Getenv("MONGODB_USERNAME"),
			os.Getenv("MONGODB_PASSWORD"),
		)
	}

	return e.mongodbConn
}

func (e *Env) Clickhouse() *clickhouse.Connection {
	e.t.Helper()

	if e.clickhouseConn == nil {
		e.clickhouseConn = clickhouse.New(
			os.Getenv("CLICKHOUSE_URL"),
			os.Getenv("CLICKHOUSE_DATABASE"),
			os.Getenv("CLICKHOUSE_USERNAME"),
			os.Getenv("CLICKHOUSE_PASSWORD"),
		)
	}

	return e.clickhouseConn
}

func (e *Env) Rabbitmq() *rabbitmq.Connection {
	e.t.Helper()

	if e.rabbitmqConn == nil {
		cfg := config.LoadRabbitmqFromEnv()
		e.rabbitmqConn = rabbitmq.New(cfg.AMQPURL(), cfg.QueuePrefix())
	}

	return e.rabbitmqConn
}

func Ptr[T any](value T) *T {
	return &value
}

func Unique(prefix string) string {
	var raw [4]byte
	_, _ = rand.Read(raw[:])

	return fmt.Sprintf("%s-%d-%s", prefix, uniqueSeq.Add(1), hex.EncodeToString(raw[:]))
}

// PreventStrayHTTP blocks outbound requests on http.DefaultTransport except for loopback
// test servers and the isolated test-clickhouse container.
func PreventStrayHTTP(t *testing.T, allowedHosts ...string) {
	t.Helper()

	allowed := map[string]bool{
		"127.0.0.1":       true,
		"localhost":       true,
		"::1":             true,
		"test-clickhouse": true,
	}

	for _, host := range allowedHosts {
		allowed[strings.ToLower(host)] = true
	}

	httpMu.Lock()
	previous := http.DefaultTransport
	http.DefaultTransport = &strayGuardTransport{
		base:    previous,
		allowed: allowed,
	}
	httpMu.Unlock()

	t.Cleanup(func() {
		httpMu.Lock()
		http.DefaultTransport = previous
		httpMu.Unlock()
	})
}

type strayGuardTransport struct {
	base    http.RoundTripper
	allowed map[string]bool
}

func (t *strayGuardTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	host := strings.ToLower(req.URL.Hostname())

	if !t.allowed[host] {
		return nil, fmt.Errorf("stray HTTP request blocked: %s %s", req.Method, req.URL.String())
	}

	return t.base.RoundTrip(req)
}

func findModuleRoot() (string, error) {
	dir, err := os.Getwd()

	if err != nil {
		return "", err
	}

	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}

		parent := filepath.Dir(dir)

		if parent == dir {
			return "", fmt.Errorf("go.mod not found above working directory")
		}

		dir = parent
	}
}
