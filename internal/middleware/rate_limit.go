package middleware

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"RouteVaire/pkg/apperror"
	"RouteVaire/pkg/response"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

const tokenBucketLua = `
local key = KEYS[1]
local capacity = tonumber(ARGV[1])
local refill_rate = tonumber(ARGV[2])
local now_ms = tonumber(ARGV[3])
local ttl_ms = tonumber(ARGV[4])

local data = redis.call("HMGET", key, "tokens", "last_refill")
local tokens = tonumber(data[1])
local last_refill = tonumber(data[2])

if tokens == nil or last_refill == nil then
	tokens = capacity
	last_refill = now_ms
else
	local elapsed_ms = math.max(0, now_ms - last_refill)
	local refilled = (elapsed_ms / 1000.0) * refill_rate
	tokens = math.min(capacity, tokens + refilled)
	last_refill = now_ms
end

local allowed = 0
local retry_after_ms = 0

if tokens >= 1 then
	tokens = tokens - 1
	allowed = 1
else
	retry_after_ms = math.ceil(((1.0 - tokens) / refill_rate) * 1000.0)
end

redis.call("HSET", key, "tokens", tostring(tokens), "last_refill", tostring(last_refill))
redis.call("PEXPIRE", key, ttl_ms)

return {allowed, math.floor(tokens), retry_after_ms}
`

type BucketConfig struct {
	Capacity     float64
	RefillPerSec float64
}

type RateLimitResult struct {
	Allowed    bool
	Remaining  int64
	RetryAfter time.Duration
}

type RateLimiter interface {
	Allow(ctx context.Context, key string, cfg BucketConfig) (RateLimitResult, error)
}

type RedisTokenBucket struct {
	rdb    *redis.Client
	script *redis.Script
}

func NewRedisTokenBucket(rdb *redis.Client) *RedisTokenBucket {
	return &RedisTokenBucket{
		rdb:    rdb,
		script: redis.NewScript(tokenBucketLua),
	}
}

func (b *RedisTokenBucket) Allow(ctx context.Context, key string, cfg BucketConfig) (RateLimitResult, error) {
	if cfg.Capacity < 1 || cfg.RefillPerSec <= 0 {
		return RateLimitResult{Allowed: true}, nil
	}

	nowMs := time.Now().UnixMilli()
	ttlMs := int64(math.Ceil((cfg.Capacity/cfg.RefillPerSec)*1000.0)) * 2
	if ttlMs < 1000 {
		ttlMs = 1000
	}

	res, err := b.script.Run(ctx, b.rdb, []string{key}, cfg.Capacity, cfg.RefillPerSec, nowMs, ttlMs).Int64Slice()
	if err != nil {
		return RateLimitResult{}, err
	}
	if len(res) < 3 {
		return RateLimitResult{}, fmt.Errorf("unexpected rate limit script result length: %d", len(res))
	}

	return RateLimitResult{
		Allowed:    res[0] == 1,
		Remaining:  res[1],
		RetryAfter: time.Duration(res[2]) * time.Millisecond,
	}, nil
}

func AuthRateLimit(rdb *redis.Client) gin.HandlerFunc {
	if rdb == nil {
		return func(c *gin.Context) {
			c.Next()
		}
	}

	ipCfg := BucketConfig{
		Capacity:     20,
		RefillPerSec: 20.0 / 60.0,
	}
	emailCfg := BucketConfig{
		Capacity:     5,
		RefillPerSec: 5.0 / 60.0,
	}

	return RateLimit(NewRedisTokenBucket(rdb), ipCfg, emailCfg)
}

func RateLimit(limiter RateLimiter, ipCfg, emailCfg BucketConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		route := c.FullPath()
		if route == "" {
			route = c.Request.URL.Path
		}

		if !checkBucket(c, limiter, "ip", route, c.ClientIP(), ipCfg) {
			return
		}

		if email := extractEmail(c); email != "" {
			if !checkBucket(c, limiter, "email", route, email, emailCfg) {
				return
			}
		}

		c.Next()
	}
}

func checkBucket(c *gin.Context, limiter RateLimiter, scope, route, identifier string, cfg BucketConfig) bool {
	key := fmt.Sprintf("ratelimit:%s:%s:%s", scope, route, identifier)
	res, err := limiter.Allow(c.Request.Context(), key, cfg)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "something went wrong")
		c.Abort()
		return false
	}

	c.Header("X-RateLimit-Limit", strconv.FormatInt(int64(cfg.Capacity), 10))
	c.Header("X-RateLimit-Remaining", strconv.FormatInt(res.Remaining, 10))

	if !res.Allowed {
		retryAfterSec := int64(math.Ceil(res.RetryAfter.Seconds()))
		if retryAfterSec < 1 {
			retryAfterSec = 1
		}
		c.Header("Retry-After", strconv.FormatInt(retryAfterSec, 10))
		response.Error(c, http.StatusTooManyRequests, apperror.ErrRateLimitExceeded.Error())
		c.Abort()
		return false
	}

	return true
}

func extractEmail(c *gin.Context) string {
	if c.Request.Body == nil {
		return ""
	}

	rawBody := c.Request.Body
	body, err := io.ReadAll(rawBody)
	_ = rawBody.Close()
	c.Request.Body = io.NopCloser(bytes.NewBuffer(body))
	if err != nil || len(body) == 0 {
		return ""
	}

	var payload struct {
		Email string `json:"email"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return ""
	}

	return strings.ToLower(strings.TrimSpace(payload.Email))
}
