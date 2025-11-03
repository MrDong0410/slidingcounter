package slidingcounter

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"github.com/redis/go-redis/v9"
	"time"
)

type RollStat struct {
	cli    *redis.Client
	n      int      // 最近n的统计周期
	cycle  cycleKey // 统计粒度
	prefix string
	expire time.Duration

	addSha string
	getSha string
}

// NewRollStat 理论上一个需求一个统计的类别
func NewRollStat(cli *redis.Client, prefix string, cycle cycleKey, n int, expire time.Duration) *RollStat {
	return &RollStat{
		cli:    cli,
		cycle:  cycle,
		n:      n,
		prefix: prefix,
		expire: expire,

		addSha: addSha,
		getSha: getSha,
	}
}

//go:embed script/add.lua
var addSha string

//go:embed script/get.lua
var getSha string

func key(prefix string, target any, key string) string {
	return fmt.Sprintf("roll_stat:%v:%v:%v", prefix, target, key)
}

func totalKey(prefix string, target any, cycle cycleKey) string {
	return fmt.Sprintf("roll_stat_total:%v:%v:%v", prefix, target, cycle.Key(0))
}

func (r *RollStat) Add(ctx context.Context, target any, score int64) error {
	keys := make([]string, 2)
	keys[0] = totalKey(r.prefix, target, r.cycle)
	keys[1] = key(r.prefix, target, r.cycle.Key(0))
	vals := make([]any, 2)
	vals[0] = score
	vals[1] = r.expire
	_, err := r.cli.Eval(ctx, r.addSha, keys, vals).Result()
	return err
}

func (r *RollStat) Sub(ctx context.Context, target any, score int64) error {
	return r.Add(ctx, target, -score)
}

func (r *RollStat) Get(ctx context.Context, target any) (int64, error) {
	keys := make([]string, r.n+1)
	keys[0] = totalKey(r.prefix, target, r.cycle)
	for i := 0; i < r.n; i++ {
		keys[i+1] = key(r.prefix, target, r.cycle.Key(-i))
	}
	fmt.Println(keys)
	cmd, err := r.cli.Eval(ctx, r.getSha, keys).Result()
	if err != nil {
		return 0, err
	}
	ret, ok := cmd.(int64)
	if !ok {
		return 0, errors.New("RollStat Get Assert fail")
	}
	return ret, nil
}
