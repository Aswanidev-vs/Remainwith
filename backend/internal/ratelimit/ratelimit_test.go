package ratelimit

import "testing"

func TestRateLimiterAllow(t *testing.T) {
	rl := NewRateLimiter(1, 2) // 1 token/sec, burst 2
	if !rl.Allow("ip1") { t.Fatal("first should allow") }
	if !rl.Allow("ip1") { t.Fatal("second should allow") }
	if rl.Allow("ip1") { t.Fatal("third should be limited") }
	if !rl.Allow("ip2") { t.Fatal("other key should allow") }
}
