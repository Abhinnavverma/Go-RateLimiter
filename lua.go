package goratelimiter

var TokenBucket = `
local key = KEYS[1]

local capacity = tonumber(ARGV[1])
local refill_rate = tonumber(ARGV[2])
local now = tonumber(ARGV[3])

-- get current state
local data = redis.call("HMGET", key, "tokens", "last_refill")

local tokens = tonumber(data[1])
local last_refill = tonumber(data[2])

-- first-time user
if tokens == nil then
    tokens = capacity
    last_refill = now
end

-- refill tokens
local elapsed = (now - last_refill) / 1000.0
local refill = elapsed * refill_rate
tokens = math.min(capacity, tokens + refill)

local allowed = 0

-- check if request can pass
if tokens >= 1 then
    allowed = 1
    tokens = tokens - 1
end

-- update state
redis.call("HMSET", key,
    "tokens", tokens,
    "last_refill", now
)

-- set expiry (cleanup inactive users)
redis.call("PEXPIRE", key, 60000)

-- return result
return {allowed, math.floor(tokens)}
`
