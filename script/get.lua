 -- redis_total.lua

 -- 第一个 key 是 total，后面的 key 是要加的其他 key
 local totalKey = KEYS[1]
 local totalVal = redis.call('GET', totalKey)

 -- 如果 total 已存在，直接返回
 if totalVal then
     return totalVal
 end

 -- 否则计算总和
 local sum = 0
 for i = 2, #KEYS do
     local v = redis.call('GET', KEYS[i])
     if v then
         sum = sum + tonumber(v)
     end
 end

 -- 写入 total
 redis.call('SET', totalKey, sum)

 return sum