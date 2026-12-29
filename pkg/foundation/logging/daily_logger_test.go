package logging

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDailyFileLoggerWritesDailyLogFile(t *testing.T) {
	dir := t.TempDir()

	daily, err := NewDailyFileLogger(dir, 7)
	require.NoError(t, err)

	daily.Logger().Error("failed_job", "job", "notification.send", "payload", `{"id":"n-1"}`)
	require.NoError(t, daily.Close())

	logPath := filepath.Join(dir, time.Now().Format("2006-01-02")+".log")
	content, err := os.ReadFile(logPath)
	require.NoError(t, err)

	assert.Contains(t, string(content), "ERROR failed_job")
	assert.Contains(t, string(content), "job=notification.send")
	assert.Contains(t, string(content), `payload={"id":"n-1"}`)
}
