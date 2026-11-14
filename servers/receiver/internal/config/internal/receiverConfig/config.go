package receiverConfig

import (
	"log/slog"
	"os"
	"strconv"
	"sync"
)

var once sync.Once
var instance Config

type Config interface {
	SocketPort() string
	TransporterBatchSize() int
}

type receiver struct {
	socketPort           string
	transporterBatchSize int
}

func Get() Config {
	once.Do(func() {
		instance = &receiver{
			socketPort:           os.Getenv("SOCKET_PORT"),
			transporterBatchSize: transporterBatchSizeFromEnv(),
		}
	})

	return instance
}

func (c *receiver) SocketPort() string {
	return c.socketPort
}

func (c *receiver) TransporterBatchSize() int {
	return c.transporterBatchSize
}

// Larger batches reduce write overhead; the limit bounds memory held during transport.
const defaultBatchSize = 5000

func transporterBatchSizeFromEnv() int {
	value := os.Getenv("TRANSPORTER_BATCH_SIZE")

	if value == "" {
		return defaultBatchSize
	}

	size, err := strconv.Atoi(value)

	if err != nil || size <= 0 {
		slog.Error("TRANSPORTER_BATCH_SIZE must be a positive number, got " + value + ", using " + strconv.Itoa(defaultBatchSize))

		return defaultBatchSize
	}

	return size
}
