package limiter

import (
	"context"
	"testing"
	"time"

	"github.com/Huafanfan/concurrency_limit/limits_core/limit"
)

func TestResolvePartitionSupportsTypedContextKey(t *testing.T) {
	algo := limit.NewAIMDLimit(10, limit.DefaultBackoffRatio, limit.DefaultTimeout, 100, 1)
	partitions := []*Partition{
		{Name: "normal", Percent: 0.8},
		{Name: "debug", Percent: 0.2},
	}
	limiter := NewPartitionedLimiter(algo, partitions)

	ctx := WithPartitionName(context.Background(), "normal")
	p := limiter.ResolvePartition(ctx)
	if p == nil || p.Name != "normal" {
		t.Fatalf("expected partition normal, got %#v", p)
	}
}

func TestOnNewLimitUpdatesUnknownPartition(t *testing.T) {
	algo := limit.NewAIMDLimit(10, limit.DefaultBackoffRatio, limit.DefaultTimeout, 100, 1)
	limiter := NewPartitionedLimiter(algo, []*Partition{
		{Name: "normal", Percent: 0.5},
	})

	limiter.OnNewLimit(20)
	if limiter.UnknownPartition.Limit != 1 {
		t.Fatalf("expected unknown partition limit to be at least 1, got %d", limiter.UnknownPartition.Limit)
	}
}

func TestAcquireRejectsWhenPartitionAndGlobalLimitsReached(t *testing.T) {
	algo := limit.NewAIMDLimit(1, limit.DefaultBackoffRatio, limit.DefaultTimeout, 100, 1)
	partitions := []*Partition{
		{Name: "normal", Percent: 1},
	}
	limiter := NewPartitionedLimiter(algo, partitions)

	ctx := WithPartitionName(context.Background(), "normal")
	first := limiter.Acquire(ctx)
	if first == nil {
		t.Fatal("expected first acquire to succeed")
	}

	second := limiter.Acquire(ctx)
	if second != nil {
		t.Fatal("expected second acquire to be rejected")
	}
	first.OnSuccess(time.Now().UnixNano())
}
