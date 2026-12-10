package service

import (
	"context"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func setGroupConcurrencyTestLimits(t *testing.T, limits map[string]int, interval time.Duration) {
	t.Helper()
	oldResolver := groupConcurrencyLimitResolver
	oldInterval := groupConcurrencyPollInterval
	groupConcurrencyLimitResolver = func(group string) int {
		return limits[group]
	}
	groupConcurrencyPollInterval = interval
	t.Cleanup(func() {
		groupConcurrencyLimitResolver = oldResolver
		groupConcurrencyPollInterval = oldInterval
	})
}

func TestAcquireGroupConcurrencyUnlimitedDoesNotBlock(t *testing.T) {
	setGroupConcurrencyTestLimits(t, map[string]int{}, time.Second)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	release, err := AcquireGroupConcurrency(ctx, 9001, "unlimited-group")
	require.NoError(t, err)
	require.NotNil(t, release)
	release()
}

func TestGroupConcurrencyLimitIsPerUserAndGroup(t *testing.T) {
	setGroupConcurrencyTestLimits(t, map[string]int{"limit-vip": 1}, 50*time.Millisecond)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	releaseFirst, err := AcquireGroupConcurrency(ctx, 9101, "limit-vip")
	require.NoError(t, err)

	// The same user in the same group is queued.
	blockedCtx, blockedCancel := context.WithTimeout(context.Background(), 120*time.Millisecond)
	defer blockedCancel()
	_, err = AcquireGroupConcurrency(blockedCtx, 9101, "limit-vip")
	require.ErrorIs(t, err, context.DeadlineExceeded)

	// Another group for the same user is unlimited.
	releaseOtherGroup, err := AcquireGroupConcurrency(ctx, 9101, "limit-default")
	require.NoError(t, err)
	releaseOtherGroup()

	// Another user in the same group has a separate slot.
	releaseOtherUser, err := AcquireGroupConcurrency(ctx, 9102, "limit-vip")
	require.NoError(t, err)
	releaseOtherUser()

	// Releasing the first request admits the same user again.
	releaseFirst()
	releaseSecond, err := AcquireGroupConcurrency(ctx, 9101, "limit-vip")
	require.NoError(t, err)
	releaseSecond()
}

func TestGroupConcurrencyQueuedRequestResumesAfterRelease(t *testing.T) {
	setGroupConcurrencyTestLimits(t, map[string]int{"limit-queue": 1}, 50*time.Millisecond)

	releaseFirst, err := AcquireGroupConcurrency(context.Background(), 9201, "limit-queue")
	require.NoError(t, err)

	acquired := make(chan func(), 1)
	acquireErr := make(chan error, 1)
	go func() {
		release, err := AcquireGroupConcurrency(context.Background(), 9201, "limit-queue")
		if err != nil {
			acquireErr <- err
			return
		}
		acquired <- release
	}()

	select {
	case <-acquired:
		t.Fatal("second request acquired a slot before the first was released")
	case err := <-acquireErr:
		t.Fatalf("second request failed: %v", err)
	case <-time.After(80 * time.Millisecond):
	}

	releaseFirst()

	select {
	case release := <-acquired:
		release()
	case err := <-acquireErr:
		t.Fatalf("queued request failed: %v", err)
	case <-time.After(time.Second):
		t.Fatal("queued request did not resume after release")
	}
}

func TestGroupConcurrencyRaisedLimitAdmitsQueuedRequest(t *testing.T) {
	limits := map[string]int{"limit-raise": 1}
	setGroupConcurrencyTestLimits(t, limits, 10*time.Millisecond)

	releaseFirst, err := AcquireGroupConcurrency(context.Background(), 9301, "limit-raise")
	require.NoError(t, err)

	var limit atomic.Int32
	limit.Store(1)
	oldResolver := groupConcurrencyLimitResolver
	groupConcurrencyLimitResolver = func(group string) int {
		if group == "limit-raise" {
			return int(limit.Load())
		}
		return 0
	}
	t.Cleanup(func() { groupConcurrencyLimitResolver = oldResolver })

	acquired := make(chan func(), 1)
	go func() {
		release, err := AcquireGroupConcurrency(context.Background(), 9301, "limit-raise")
		if err != nil {
			return
		}
		acquired <- release
	}()

	select {
	case <-acquired:
		t.Fatal("queued request acquired a slot before the limit was raised")
	case <-time.After(50 * time.Millisecond):
	}

	limit.Store(2)

	select {
	case release := <-acquired:
		release()
	case <-time.After(time.Second):
		t.Fatal("queued request did not resume after the limit was raised")
	}
	releaseFirst()
}

func TestGroupConcurrencyCanceledWaiterDoesNotLeakSlot(t *testing.T) {
	setGroupConcurrencyTestLimits(t, map[string]int{"limit-cancel": 1}, 50*time.Millisecond)

	releaseFirst, err := AcquireGroupConcurrency(context.Background(), 9401, "limit-cancel")
	require.NoError(t, err)

	canceledCtx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = AcquireGroupConcurrency(canceledCtx, 9401, "limit-cancel")
	require.ErrorIs(t, err, context.Canceled)

	releaseFirst()

	releaseAfter, err := AcquireGroupConcurrency(context.Background(), 9401, "limit-cancel")
	require.NoError(t, err)
	releaseAfter()
}

func TestGroupConcurrencyReleaseIsIdempotent(t *testing.T) {
	setGroupConcurrencyTestLimits(t, map[string]int{"limit-release": 1}, 50*time.Millisecond)

	releaseFirst, err := AcquireGroupConcurrency(context.Background(), 9501, "limit-release")
	require.NoError(t, err)
	releaseFirst()
	releaseFirst()

	releaseSecond, err := AcquireGroupConcurrency(context.Background(), 9501, "limit-release")
	require.NoError(t, err)

	blockedCtx, blockedCancel := context.WithTimeout(context.Background(), 80*time.Millisecond)
	defer blockedCancel()
	_, err = AcquireGroupConcurrency(blockedCtx, 9501, "limit-release")
	require.ErrorIs(t, err, context.DeadlineExceeded)

	releaseSecond()
}

func TestGroupConcurrencyUsageSnapshot(t *testing.T) {
	setGroupConcurrencyTestLimits(t, map[string]int{"usage-limit": 2}, 50*time.Millisecond)

	oldResolver := groupConcurrencyUsernameResolver
	groupConcurrencyUsernameResolver = func(userId int) string {
		return fmt.Sprintf("user-%d", userId)
	}
	t.Cleanup(func() { groupConcurrencyUsernameResolver = oldResolver })

	releaseFirst, err := AcquireGroupConcurrency(context.Background(), 9701, "usage-limit")
	require.NoError(t, err)
	releaseSecond, err := AcquireGroupConcurrency(context.Background(), 9702, "usage-limit")
	require.NoError(t, err)

	usage := GetGroupConcurrencyUsage()
	first := findGroupConcurrencyUsage(usage, "usage-limit", 9701)
	require.NotNil(t, first)
	require.Equal(t, "user-9701", first.Username)
	require.Equal(t, 1, first.Active)
	require.Equal(t, 0, first.Waiting)
	require.Equal(t, 2, first.Limit)
	second := findGroupConcurrencyUsage(usage, "usage-limit", 9702)
	require.NotNil(t, second)
	require.Equal(t, 1, second.Active)

	releaseFirst()
	usage = GetGroupConcurrencyUsage()
	require.Nil(t, findGroupConcurrencyUsage(usage, "usage-limit", 9701))

	releaseSecond()
}

func findGroupConcurrencyUsage(usage []GroupConcurrencyUsage, group string, userId int) *GroupConcurrencyUsage {
	for i := range usage {
		if usage[i].Group == group && usage[i].UserId == userId {
			return &usage[i]
		}
	}
	return nil
}
