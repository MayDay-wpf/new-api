package service

import (
	"context"
	"sort"
	"sync"
	"time"

	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/setting/ratio_setting"
)

// groupConcurrencyPollInterval bounds how long a queued request waits before
// re-reading the configured limit. It lets a raised limit admit queued
// requests even when no in-flight request finishes.
var groupConcurrencyPollInterval = time.Second

// groupConcurrencyLimitResolver is a variable so tests can provide limits
// without mutating the global pricing configuration.
var groupConcurrencyLimitResolver = ratio_setting.GetGroupMaxConcurrency

type groupConcurrencyKey struct {
	userId int
	group  string
}

type groupConcurrencyWaiter struct {
	ready   chan struct{}
	granted bool
}

type groupConcurrencyGate struct {
	mu      sync.Mutex
	active  int
	waiters []*groupConcurrencyWaiter
}

var (
	groupConcurrencyGatesMu sync.Mutex
	groupConcurrencyGates   = make(map[groupConcurrencyKey]*groupConcurrencyGate)
)

func groupConcurrencyGateFor(key groupConcurrencyKey) *groupConcurrencyGate {
	groupConcurrencyGatesMu.Lock()
	defer groupConcurrencyGatesMu.Unlock()
	gate := groupConcurrencyGates[key]
	if gate == nil {
		gate = &groupConcurrencyGate{}
		groupConcurrencyGates[key] = gate
	}
	return gate
}

// AcquireGroupConcurrency reserves one concurrency slot for the user in the
// group. It blocks in a queue while the per-user limit is reached; saturation
// never rejects a request. The returned release function must be called once
// the upstream response is complete.
//
// A group with no configured limit (or a limit <= 0) returns a no-op release
// and never blocks.
func AcquireGroupConcurrency(ctx context.Context, userId int, group string) (func(), error) {
	if userId <= 0 || group == "" {
		return func() {}, nil
	}
	if groupConcurrencyLimitResolver(group) <= 0 {
		return func() {}, nil
	}
	if ctx == nil {
		ctx = context.Background()
	}

	gate := groupConcurrencyGateFor(groupConcurrencyKey{userId: userId, group: group})
	for {
		gate.mu.Lock()
		limit := groupConcurrencyLimitResolver(group)
		if limit <= 0 {
			gate.mu.Unlock()
			return func() {}, nil
		}
		if len(gate.waiters) == 0 && gate.active < limit {
			gate.active++
			gate.mu.Unlock()
			return gate.newRelease(group), nil
		}
		waiter := &groupConcurrencyWaiter{ready: make(chan struct{})}
		gate.waiters = append(gate.waiters, waiter)
		gate.mu.Unlock()

		timer := time.NewTimer(groupConcurrencyPollInterval)
		select {
		case <-waiter.ready:
			timer.Stop()
			return gate.newRelease(group), nil
		case <-ctx.Done():
			timer.Stop()
			gate.mu.Lock()
			if waiter.granted {
				// The slot was granted between the timer and cancellation:
				// hand it to the next waiter instead of leaking it.
				gate.active--
				gate.wakeLocked(groupConcurrencyLimitResolver(group))
			} else {
				gate.removeWaiterLocked(waiter)
			}
			gate.mu.Unlock()
			return nil, ctx.Err()
		case <-timer.C:
			gate.mu.Lock()
			if waiter.granted {
				gate.mu.Unlock()
				return gate.newRelease(group), nil
			}
			gate.removeWaiterLocked(waiter)
			gate.mu.Unlock()
		}
	}
}

func (g *groupConcurrencyGate) newRelease(group string) func() {
	var once sync.Once
	return func() {
		once.Do(func() {
			g.mu.Lock()
			defer g.mu.Unlock()
			if g.active <= 0 {
				return
			}
			g.active--
			g.wakeLocked(groupConcurrencyLimitResolver(group))
		})
	}
}

// wakeLocked admits waiters in FIFO order while capacity remains. A
// non-positive limit means unlimited, so every waiter is admitted.
func (g *groupConcurrencyGate) wakeLocked(limit int) {
	for len(g.waiters) > 0 {
		if limit > 0 && g.active >= limit {
			return
		}
		waiter := g.waiters[0]
		g.waiters = g.waiters[1:]
		waiter.granted = true
		g.active++
		close(waiter.ready)
	}
}

func (g *groupConcurrencyGate) removeWaiterLocked(target *groupConcurrencyWaiter) {
	for i, waiter := range g.waiters {
		if waiter == target {
			g.waiters = append(g.waiters[:i], g.waiters[i+1:]...)
			return
		}
	}
}

// GroupConcurrencyUsage is one live (group, user) occupancy snapshot.
type GroupConcurrencyUsage struct {
	Group    string `json:"group"`
	UserId   int    `json:"user_id"`
	Username string `json:"username"`
	Active   int    `json:"active"`
	Waiting  int    `json:"waiting"`
	Limit    int    `json:"limit"`
}

// groupConcurrencyUsernameResolver is a variable so tests can avoid the user
// cache and database.
var groupConcurrencyUsernameResolver = func(userId int) string {
	if userId <= 0 {
		return ""
	}
	user, err := model.GetUserCache(userId)
	if err != nil || user == nil {
		return ""
	}
	return user.Username
}

const groupConcurrencyUsernameTTL = time.Minute

type groupConcurrencyUsernameEntry struct {
	username  string
	expiresAt time.Time
}

var groupConcurrencyUsernameCache = struct {
	sync.Mutex
	entries map[int]groupConcurrencyUsernameEntry
}{
	entries: make(map[int]groupConcurrencyUsernameEntry),
}

func lookupGroupConcurrencyUsername(userId int) string {
	now := time.Now()
	groupConcurrencyUsernameCache.Lock()
	entry, ok := groupConcurrencyUsernameCache.entries[userId]
	groupConcurrencyUsernameCache.Unlock()
	if ok && now.Before(entry.expiresAt) {
		return entry.username
	}

	username := groupConcurrencyUsernameResolver(userId)
	groupConcurrencyUsernameCache.Lock()
	groupConcurrencyUsernameCache.entries[userId] = groupConcurrencyUsernameEntry{
		username:  username,
		expiresAt: now.Add(groupConcurrencyUsernameTTL),
	}
	groupConcurrencyUsernameCache.Unlock()
	return username
}

// GetGroupConcurrencyUsage returns the current per-user occupancy of every
// non-idle concurrency gate. Queue-only entries are included so administrators
// can see requests waiting for a slot.
func GetGroupConcurrencyUsage() []GroupConcurrencyUsage {
	usage := make([]GroupConcurrencyUsage, 0)

	groupConcurrencyGatesMu.Lock()
	for key, gate := range groupConcurrencyGates {
		gate.mu.Lock()
		active := gate.active
		waiting := len(gate.waiters)
		gate.mu.Unlock()
		if active <= 0 && waiting <= 0 {
			continue
		}
		usage = append(usage, GroupConcurrencyUsage{
			Group:   key.group,
			UserId:  key.userId,
			Active:  active,
			Waiting: waiting,
			Limit:   groupConcurrencyLimitResolver(key.group),
		})
	}
	groupConcurrencyGatesMu.Unlock()

	for i := range usage {
		usage[i].Username = lookupGroupConcurrencyUsername(usage[i].UserId)
	}
	sort.Slice(usage, func(i, j int) bool {
		if usage[i].Group != usage[j].Group {
			return usage[i].Group < usage[j].Group
		}
		if usage[i].Active != usage[j].Active {
			return usage[i].Active > usage[j].Active
		}
		return usage[i].UserId < usage[j].UserId
	})
	return usage
}
