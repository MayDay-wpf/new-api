package operation_setting

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/setting/config"
)

const (
	BillingDiscountMatchAny = "any" // 用户命中 或 UA 命中
	BillingDiscountMatchAll = "all" // 用户命中 且 UA 命中

	BillingDiscountUAContains = "contains" // 包含匹配（不区分大小写）
	BillingDiscountUAExact    = "exact"    // 完全相等（不区分大小写）

	// MaxBillingDiscountRatio bounds the multiplier so a typo cannot turn a
	// discount into an extreme surcharge.
	MaxBillingDiscountRatio = 10.0
)

// BillingDiscountSchedule 描述规则的重复生效时间窗口，语义见 TimeWindowSchedule。
type BillingDiscountSchedule = TimeWindowSchedule

// BillingDiscountRule 是一条折扣规则：命中后最终计费乘以 Ratio。
// 条件只统计非空列表：any 模式任一条件命中即生效，all 模式要求全部命中；
// 没有任何条件的规则永不命中。渠道条件按请求实际使用的渠道判断，
// 且渠道列表始终是硬性限制：请求落在列表之外的渠道时规则一律不生效
// （列表只在渠道尚未确定时留给其它条件判断）。
type BillingDiscountRule struct {
	Name       string                   `json:"name"`
	Enabled    bool                     `json:"enabled"`
	Ratio      float64                  `json:"ratio"`
	UserIds    []int                    `json:"user_ids"`
	ChannelIds []int                    `json:"channel_ids"`
	UserAgents []string                 `json:"user_agents"`
	MatchMode  string                   `json:"match_mode"`
	UAMatch    string                   `json:"ua_match"`
	Schedule   *BillingDiscountSchedule `json:"schedule,omitempty"`
}

type BillingDiscountSetting struct {
	Rules []BillingDiscountRule `json:"rules"`
}

var billingDiscountSetting = BillingDiscountSetting{
	Rules: []BillingDiscountRule{},
}

func init() {
	config.GlobalConfig.Register("billing_discount_setting", &billingDiscountSetting)
}

// ValidateBillingDiscountRules checks every rule before it is stored, so the
// billing path never sees a non-positive or unbounded multiplier.
func ValidateBillingDiscountRules(rules []BillingDiscountRule) error {
	for i, rule := range rules {
		if math.IsNaN(rule.Ratio) || rule.Ratio <= 0 || rule.Ratio > MaxBillingDiscountRatio {
			return fmt.Errorf("rule %d: ratio must be greater than 0 and at most %g", i+1, MaxBillingDiscountRatio)
		}
		switch rule.MatchMode {
		case "", BillingDiscountMatchAny, BillingDiscountMatchAll:
		default:
			return fmt.Errorf("rule %d: invalid match mode %q", i+1, rule.MatchMode)
		}
		switch rule.UAMatch {
		case "", BillingDiscountUAContains, BillingDiscountUAExact:
		default:
			return fmt.Errorf("rule %d: invalid user agent match %q", i+1, rule.UAMatch)
		}
		if err := rule.Schedule.Validate(); err != nil {
			return fmt.Errorf("rule %d: %w", i+1, err)
		}
	}
	return nil
}

func (rule BillingDiscountRule) matchesUserAgent(userAgent string) bool {
	userAgent = strings.ToLower(strings.TrimSpace(userAgent))
	if userAgent == "" {
		return false
	}
	for _, pattern := range rule.UserAgents {
		pattern = strings.ToLower(strings.TrimSpace(pattern))
		if pattern == "" {
			continue
		}
		if rule.UAMatch == BillingDiscountUAExact {
			if userAgent == pattern {
				return true
			}
		} else if strings.Contains(userAgent, pattern) {
			return true
		}
	}
	return false
}

// Matches reports whether the rule applies to the given user, channel and
// User-Agent right now.
func (rule BillingDiscountRule) Matches(userId int, channelId int, userAgent string) bool {
	return rule.MatchesAt(userId, channelId, userAgent, time.Now())
}

// MatchesAt is Matches with an explicit clock so callers can evaluate every
// rule against the same instant (and tests stay deterministic).
func (rule BillingDiscountRule) MatchesAt(userId int, channelId int, userAgent string, now time.Time) bool {
	if !rule.Enabled {
		return false
	}
	if !rule.Schedule.IsActiveAt(now) {
		return false
	}
	// A channel list always restricts the rule, whatever the condition logic:
	// a request served by a channel outside the list never gets the discount.
	// While the serving channel is still unknown (channelId 0) the list cannot
	// be judged, so the remaining conditions decide.
	if len(rule.ChannelIds) > 0 && channelId > 0 && !slices.Contains(rule.ChannelIds, channelId) {
		return false
	}
	conditions := 0
	hits := 0
	if len(rule.UserIds) > 0 {
		conditions++
		if slices.Contains(rule.UserIds, userId) {
			hits++
		}
	}
	if len(rule.ChannelIds) > 0 {
		conditions++
		if channelId > 0 && slices.Contains(rule.ChannelIds, channelId) {
			hits++
		}
	}
	if slices.ContainsFunc(rule.UserAgents, func(s string) bool { return strings.TrimSpace(s) != "" }) {
		conditions++
		if rule.matchesUserAgent(userAgent) {
			hits++
		}
	}
	if conditions == 0 {
		return false
	}
	if rule.MatchMode == BillingDiscountMatchAll {
		return hits == conditions
	}
	return hits > 0
}

// ResolveBillingDiscount returns the lowest ratio among matching rules, or
// (1, "", false) when nothing matches. Invalid stored ratios are ignored.
// channelId is 0 while the request has no channel yet; the channel conditions of
// a rule are then left undecided and its other conditions decide.
func ResolveBillingDiscount(userId int, channelId int, userAgent string) (float64, string, bool) {
	return resolveBillingDiscountAt(userId, channelId, userAgent, time.Now())
}

func resolveBillingDiscountAt(userId int, channelId int, userAgent string, now time.Time) (float64, string, bool) {
	ratio := 1.0
	name := ""
	matched := false
	for _, rule := range billingDiscountSetting.Rules {
		if math.IsNaN(rule.Ratio) || rule.Ratio <= 0 || rule.Ratio > MaxBillingDiscountRatio {
			continue
		}
		if !rule.MatchesAt(userId, channelId, userAgent, now) {
			continue
		}
		if !matched || rule.Ratio < ratio {
			ratio = rule.Ratio
			name = rule.Name
			matched = true
		}
	}
	return ratio, name, matched
}
