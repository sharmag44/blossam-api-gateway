package ratelimit

import "context"

// DistributedLimiter defines the interface for shared rate limiting (e.g. Redis).
type DistributedLimiter interface {
	AllowContext(ctx context.Context, key string) (Result, error)
}

// RedisTokenBucketScript is an atomic Redis Lua script for distributed token bucket limiting.
// KEYS[1] = bucket key
// ARGV[1] = rate (tokens per second)
// ARGV[2] = burst capacity
// ARGV[3] = current unix timestamp (seconds)
const RedisTokenBucketScript = `
local key = KEYS[1]
local rate = tonumber(ARGV[1])
local burst = tonumber(ARGV[2])
local now = tonumber(ARGV[3])

local data = redis.call("HMGET", key, "tokens", "last")
local tokens = tonumber(data[1])
local last = tonumber(data[2])

if tokens == nil then
  tokens = burst
  last = now
end

local elapsed = math.max(0, now - last)
tokens = math.min(burst, tokens + elapsed * rate)

local allowed = 0
local retry_after = 0
if tokens >= 1 then
  tokens = tokens - 1
  allowed = 1
else
  retry_after = math.ceil((1 - tokens) / rate)
end

redis.call("HMSET", key, "tokens", tokens, "last", now)
redis.call("EXPIRE", key, math.max(60, math.ceil(burst / rate) * 2))

return { allowed, retry_after }
`
