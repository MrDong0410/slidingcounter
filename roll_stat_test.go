package slidingcounter

import (
	"context"
	"fmt"
	"github.com/redis/go-redis/v9"
	"testing"
	"time"
)

func assertEqual(t *testing.T, expected, actual interface{}, msg string) {
	t.Helper()
	// 转换为字符串进行比较，避免类型问题
	expectedStr := fmt.Sprintf("%v", expected)
	actualStr := fmt.Sprintf("%v", actual)
	if expectedStr != actualStr {
		t.Fatalf("%s: expected %v, got %v", msg, expected, actual)
	}
	t.Logf("assert success!")
}

func TestRollStat(t *testing.T) {
	cli := redis.NewClient(&redis.Options{
		Addr: "127.0.0.1:6379",
	})
	defer cli.Close()
	const (
		testPrefix = "test_prefix"
		testTarget = "test_score"
	)
	var cycleKey = &testMinuteCycle{}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	stat := NewRollStat(cli, testPrefix, cycleKey, 5, 86400)
	err := stat.Add(ctx, testTarget, 1)
	if err != nil {
		t.Fatalf("TestRollStat Add fail. err: %v", err)
		return
	}
	time.Sleep(1 * time.Second)
	err = stat.Add(ctx, testTarget, 1)
	if err != nil {
		t.Fatalf("TestRollStat Add2 fail. err: %v", err)
		return
	}
	time.Sleep(1 * time.Minute)
	err = stat.Add(ctx, testTarget, 1)
	if err != nil {
		t.Fatalf("TestRollStat Add3 fail. err: %v", err)
		return
	}
	// 打印当前的数据
	score, err := stat.Get(ctx, testTarget)
	if err != nil {
		t.Fatalf("TestRollStat Get fail. err: %v", err)
		return
	}
	// 断言 score = 3
	assertEqual(t, 3, score, "Score should be 3")
	// get之后，存在一次total key，那么这里add也会加到total里面
	err = stat.Add(ctx, testTarget, 1)
	if err != nil {
		t.Fatalf("TestRollStat Add4 fail. err: %v", err)
		return
	}
}

type testMinuteCycle struct {
}

func (t *testMinuteCycle) Key(offset int) string {
	return time.Now().Add(time.Duration(offset) * time.Minute).Format("200601021504")
}
