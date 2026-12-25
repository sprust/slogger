package config

import "testing"

func TestHardcodedStorageNamesIgnoreEnv(t *testing.T) {
	t.Setenv("MYSQL_TABLE_SERVICES", "custom_services")
	t.Setenv("MYSQL_TABLE_WATCHERS", "custom_watchers")
	t.Setenv("MONGODB_COLL_BUFFER", "custom_buffer")
	t.Setenv("MONGODB_COLL_INVALID_BUFFER", "custom_invalid_buffer")
	t.Setenv("MONGODB_COLL_PENDING_TRACES", "custom_pending_traces")
	t.Setenv("MONGODB_COLL_TRACE_METRICS", "custom_trace_metrics")
	t.Setenv("MONGODB_COLL_WATCHER_TIMELINES", "custom_watcher_timelines")
	t.Setenv("CLICKHOUSE_TABLE_TRACES", "custom_traces")

	cfg := Get()

	if got := cfg.Mysql().TableServices(); got != "services" {
		t.Fatalf("expected services, got %q", got)
	}

	if got := cfg.Mysql().TableWatchers(); got != "watchers" {
		t.Fatalf("expected watchers, got %q", got)
	}

	if got := cfg.Mongodb().CollectionBuffer(); got != "buffer" {
		t.Fatalf("expected buffer, got %q", got)
	}

	if got := cfg.Mongodb().CollectionInvalidBuffer(); got != "invalidBuffer" {
		t.Fatalf("expected invalidBuffer, got %q", got)
	}

	if got := cfg.Mongodb().CollectionPendingTraces(); got != "pendingTraces" {
		t.Fatalf("expected pendingTraces, got %q", got)
	}

	if got := cfg.Mongodb().CollectionTraceMetrics(); got != "traceMetrics" {
		t.Fatalf("expected traceMetrics, got %q", got)
	}

	if got := cfg.Mongodb().CollectionWatcherTimelines(); got != "watcherTimelines" {
		t.Fatalf("expected watcherTimelines, got %q", got)
	}

	if got := cfg.Clickhouse().TableTraces(); got != "traces" {
		t.Fatalf("expected traces, got %q", got)
	}
}
