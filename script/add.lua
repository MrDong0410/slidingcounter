local currentKey = KEYS[2]
local totalKey = KEYS[1]
local increment = tonumber(ARGV[1])
local expireSeconds = tonumber(ARGV[2])

-- 1. 当前 key 必定加
local currentVal = redis.call('INCRBY', currentKey, increment)

-- 2. 无条件设置过期时间（每次刷新 TTL）
redis.call('EXPIRE', currentKey, expireSeconds)

-- 3. totalKey 存在才加（不创建、不改 TTL）
if redis.call('EXISTS', totalKey) == 1 then
    redis.call('INCRBY', totalKey, increment)
    redis.call('EXPIRE', totalKey, expireSeconds)
end
-- 避免redis:nil，这里明确一个返回值
return 1