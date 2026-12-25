package mysqlConfig

import (
	"sync"
	"testing"
)

func TestMaxConnections(t *testing.T) {
	cases := []struct {
		name     string
		env      string
		expected int
	}{
		{name: "empty", env: "", expected: 70},
		{name: "valid", env: "25", expected: 25},
		{name: "zero", env: "0", expected: 70},
		{name: "negative", env: "-5", expected: 70},
		{name: "invalid", env: "abc", expected: 70},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			once = sync.Once{}
			instance = nil

			t.Setenv("MYSQL_MAX_CONNECTIONS", tc.env)

			if got := Get().MaxConnections(); got != tc.expected {
				t.Fatalf("expected %d, got %d", tc.expected, got)
			}
		})
	}
}
