package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestRateLimiter(t *testing.T) {
	start := time.Date(2024, 1, 8, 10, 0, 0, 0, time.UTC)
	now := start
	rl := newRateLimiter(2, time.Minute)
	rl.now = func() time.Time { return now }

	assert.True(t, rl.Allow("203.0.113.7"))
	assert.True(t, rl.Allow("203.0.113.7"))
	assert.False(t, rl.Allow("203.0.113.7"), "the third attempt in the window crosses the limit")
	assert.True(t, rl.Allow("lerato"), "each key has its own limit")

	now = start.Add(time.Minute + time.Second)
	assert.True(t, rl.Allow("203.0.113.7"), "the window has passed")
	assert.NotContains(t, rl.attempts, "lerato", "a key with no attempt in the window leaves memory")
}

func TestClientIP(t *testing.T) {
	tests := []struct {
		name    string
		headers map[string]string
		want    string
	}{
		{name: "cloudflared header", headers: map[string]string{"CF-Connecting-IP": "203.0.113.7"}, want: "203.0.113.7"},
		{name: "remote address without the header", want: "192.0.2.1"},
		{name: "X-Forwarded-For is ignored", headers: map[string]string{"X-Forwarded-For": "198.51.100.9"}, want: "192.0.2.1"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, "/login", nil)
			for k, v := range tt.headers {
				r.Header.Set(k, v)
			}

			assert.Equal(t, tt.want, clientIP(r))
		})
	}
}
