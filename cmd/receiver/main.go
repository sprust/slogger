package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"runtime"
	"slogger/cmd/receiver/socket_server"
	"slogger/cmd/receiver/traces_transporter"
	"slogger/internal/config"
	"slogger/internal/modules/trace_metric"
	"slogger/internal/modules/watcher"
	"slogger/internal/platform/mongodb"
	"slogger/internal/platform/mysql"
	"slogger/pkg/foundation/app"
	"time"

	"github.com/joho/godotenv"
)

func init() {
	err := godotenv.Load()

	if err != nil {
		panic(err)
	}
}

func main() {
	application := app.InitApp()
	socketPort := config.Get().Receiver().SocketPort()

	socketServer := socket_server.New("tcp", ":"+socketPort)
	transporterServer := traces_transporter.New()

	err := application.Run(
		socketServer.Run,
		transporterServer.Run,
		func(ctx context.Context) error {
			watcher.Get().Run(ctx)

			return nil
		},
		func(ctx context.Context) error {
			trace_metric.Get().Run(ctx)

			return nil
		},
		func(ctx context.Context) error {
			ticker := time.NewTicker(time.Second)
			defer ticker.Stop()

			for {
				if ctx.Err() != nil {
					return nil
				}

				saveStats(socketServer, transporterServer)

				select {
				case <-ctx.Done():
					return nil
				case <-ticker.C:
				}
			}
		},
	)

	closeConnections()

	if err != nil && !app.IsOnlyShutdownTimeout(err) {
		panic(err)
	}
}

func closeConnections() {
	if err := mysql.Get().Close(); err != nil {
		slog.Error("Failed to close mysql connection: " + err.Error())
	}

	closeCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if err := mongodb.Get().Close(closeCtx); err != nil {
		slog.Error("Failed to close mongodb connection: " + err.Error())
	}
}

func saveStats(socketServer *socket_server.Server, transporterServer *traces_transporter.Transporter) {
	var mem runtime.MemStats

	runtime.ReadMemStats(&mem)

	numGoroutine := uint64(runtime.NumGoroutine())
	allocMiB := float32(mem.Alloc / 1024 / 1024)
	totalAllocMiB := float32(mem.TotalAlloc / 1024 / 1024)
	sysMiB := float32(mem.Sys / 1024 / 1024)
	numGC := uint64(mem.NumGC)

	statData := struct {
		Date   string
		Memory struct {
			TotalAllocMiB float32
			AllocMiB      float32
			SysMiB        float32
		}
		NumGC        uint64
		NumGoroutine uint64
		Servers      struct {
			Socket      socket_server.Stats
			Transporter traces_transporter.Stats
		}
	}{
		Date: time.Now().Format("2006-01-02 15:04:05.000"),
		Memory: struct {
			TotalAllocMiB float32
			AllocMiB      float32
			SysMiB        float32
		}{
			TotalAllocMiB: totalAllocMiB,
			AllocMiB:      allocMiB,
			SysMiB:        sysMiB,
		},
		NumGC:        numGC,
		NumGoroutine: numGoroutine,
		Servers: struct {
			Socket      socket_server.Stats
			Transporter traces_transporter.Stats
		}{
			Socket:      socketServer.GetStats(),
			Transporter: transporterServer.GetStats(),
		},
	}

	jsonData, err := json.MarshalIndent(statData, "", "  ")

	if err != nil {
		slog.Error("Failed to marshal stats to JSON: " + err.Error())

		return
	}

	if err := os.MkdirAll("storage", 0755); err != nil {
		slog.Error("Failed to create storage directory: " + err.Error())

		return
	}

	tmpPath := "storage/stats.json.tmp"
	if err := os.WriteFile(tmpPath, jsonData, 0644); err != nil {
		slog.Error("Failed to write stats to " + tmpPath + ": " + err.Error())

		return
	}

	if err := os.Rename(tmpPath, "storage/stats.json"); err != nil {
		slog.Error("Failed to rename stats to storage/stats.json: " + err.Error())
	}
}
