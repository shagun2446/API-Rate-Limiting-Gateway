package limiter

import (
	"context"
	"fmt"
	"time"

	"github.com/yourusername/api-rate-limiting-gateway/internal/store"
)

// AllowPolicy enforces a saved rate-limit policy using Redis.
func (tb *TokenBucket) AllowPolicy(
	ctx context.Context,
	key string,
	p store.RateLimitPolicy,
) (bool, error) {

	if p.RateLimit <= 0 || p.WindowSeconds <= 0 || p.Burst < 0 {
		return false, fmt.Errorf("invalid rate limit policy")
	}

	refillRate := float64(p.RateLimit) / float64(p.WindowSeconds)

	switch p.Algorithm {

	case "token_bucket":
		return tb.Allow(
			ctx,
			key,
			p.RateLimit+p.Burst,
			refillRate,
		)

	case "fixed_window":
		return tb.allowFixedWindow(
			ctx, key, p.RateLimit, p.WindowSeconds,
		)

	case "sliding_window":
		return tb.allowSlidingWindow(
			ctx, key, p.RateLimit, p.WindowSeconds,
		)

	case "leaky_bucket":
		return tb.allowLeakyBucket(
			ctx,
			key,
			p.RateLimit+p.Burst,
			refillRate,
		)

	default:
		return false, fmt.Errorf(
			"unsupported rate limit algorithm: %s",
			p.Algorithm,
		)
	}
}

// Fixed Window: allows a maximum number of requests per aligned window.
func (tb *TokenBucket) allowFixedWindow(
	ctx context.Context,
	key string,
	limit int,
	windowSeconds int,
) (bool, error) {

	script := `
		local time = redis.call("TIME")
		local now = tonumber(time[1])

		local window = tonumber(ARGV[1])
		local limit = tonumber(ARGV[2])

		local window_id = math.floor(now / window)
		local redis_key = KEYS[1] .. ":" .. window_id

		local count = redis.call("INCR", redis_key)

		if count == 1 then
			redis.call("EXPIRE", redis_key, window + 1)
		end

		if count <= limit then
			return 1
		end

		return 0
	`

	return tb.runPolicyScript(
		ctx, script, key, windowSeconds, limit,
	)
}

// Sliding Window: tracks individual requests using a Redis sorted set.
func (tb *TokenBucket) allowSlidingWindow(
	ctx context.Context,
	key string,
	limit int,
	windowSeconds int,
) (bool, error) {

	script := `
		local time = redis.call("TIME")
		local now = tonumber(time[1]) * 1000
			+ math.floor(tonumber(time[2]) / 1000)

		local window = tonumber(ARGV[1]) * 1000
		local limit = tonumber(ARGV[2])

		local cutoff = now - window

		redis.call("ZREMRANGEBYSCORE", KEYS[1], "-inf", cutoff)

		local count = redis.call("ZCARD", KEYS[1])

		if count >= limit then
			return 0
		end

		local sequence = redis.call("INCR", KEYS[1] .. ":seq")
		local member = tostring(now) .. ":" .. tostring(sequence)

		redis.call("ZADD", KEYS[1], now, member)
		redis.call("PEXPIRE", KEYS[1], window + 1000)
		redis.call("PEXPIRE", KEYS[1] .. ":seq", window + 1000)

		return 1
	`

	return tb.runPolicyScript(
		ctx, script, key, windowSeconds, limit,
	)
}

// Leaky Bucket: maintains a queue that drains at a constant rate.
func (tb *TokenBucket) allowLeakyBucket(
	ctx context.Context,
	key string,
	capacity int,
	leakRate float64,
) (bool, error) {

	if leakRate <= 0 {
		return false, fmt.Errorf("leak rate must be positive")
	}

	script := `
		local time = redis.call("TIME")
		local now = tonumber(time[1]) * 1000
			+ math.floor(tonumber(time[2]) / 1000)

		local capacity = tonumber(ARGV[1])
		local leak_rate = tonumber(ARGV[2])

		local values = redis.call(
			"HMGET", KEYS[1], "water", "last_time"
		)

		local water = tonumber(values[1]) or 0
		local last_time = tonumber(values[2]) or now

		local elapsed = math.max(0, now - last_time)

		water = math.max(
			0,
			water - (elapsed / 1000) * leak_rate
		)

		if water + 1 > capacity then
			redis.call(
				"HSET", KEYS[1],
				"water", water,
				"last_time", now
			)
			return 0
		end

		water = water + 1

		redis.call(
			"HSET", KEYS[1],
			"water", water,
			"last_time", now
		)

		local ttl = math.ceil(capacity / leak_rate) + 1
		redis.call("EXPIRE", KEYS[1], ttl)

		return 1
	`

	return tb.runPolicyScript(
		ctx, script, key, capacity, leakRate,
	)
}

// runPolicyScript executes an atomic Redis Lua script.
func (tb *TokenBucket) runPolicyScript(
	ctx context.Context,
	script string,
	key string,
	args ...interface{},
) (bool, error) {

	result, err := tb.client.Eval(
		ctx,
		script,
		[]string{key},
		args...,
	).Int()

	if err != nil {
		return false, fmt.Errorf(
			"policy rate limiter failed: %w", err,
		)
	}

	return result == 1, nil
}

// Keep time imported for future policy timing extensions.
var _ = time.Second
