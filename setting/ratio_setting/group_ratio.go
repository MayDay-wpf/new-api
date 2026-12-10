package ratio_setting

import (
	"encoding/json"
	"errors"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/setting/config"
	"github.com/QuantumNous/new-api/types"
)

// GroupMaxConcurrencyOption is the persisted option key for the per-user
// maximum number of concurrent requests allowed in each group.
const GroupMaxConcurrencyOption = "group_ratio_setting.group_max_concurrency"

var defaultGroupRatio = map[string]float64{
	"default": 1,
	"vip":     1,
	"svip":    1,
}

var groupRatioMap = types.NewRWMap[string, float64]()

var defaultGroupGroupRatio = map[string]map[string]float64{
	"vip": {
		"edit_this": 0.9,
	},
}

var groupGroupRatioMap = types.NewRWMap[string, map[string]float64]()

var defaultGroupSpecialUsableGroup = map[string]map[string]string{}

// defaultGroupMaxConcurrency is empty: every group is unlimited until an
// administrator configures a positive limit.
var defaultGroupMaxConcurrency = map[string]int{}

// groupMaxConcurrencyMap is the map the limiter reads. The registered
// GroupRatioSetting must point at this same map, otherwise option updates land
// in a different map and every read stays empty.
var groupMaxConcurrencyMap = types.NewRWMap[string, int]()

type GroupRatioSetting struct {
	GroupRatio              *types.RWMap[string, float64]            `json:"group_ratio"`
	GroupGroupRatio         *types.RWMap[string, map[string]float64] `json:"group_group_ratio"`
	GroupSpecialUsableGroup *types.RWMap[string, map[string]string]  `json:"group_special_usable_group"`
	GroupMaxConcurrency     *types.RWMap[string, int]                `json:"group_max_concurrency"`
}

var groupRatioSetting GroupRatioSetting

func init() {
	groupSpecialUsableGroup := types.NewRWMap[string, map[string]string]()
	groupSpecialUsableGroup.AddAll(defaultGroupSpecialUsableGroup)
	groupMaxConcurrencyMap.AddAll(defaultGroupMaxConcurrency)

	groupRatioMap.AddAll(defaultGroupRatio)
	groupGroupRatioMap.AddAll(defaultGroupGroupRatio)

	groupRatioSetting = GroupRatioSetting{
		GroupSpecialUsableGroup: groupSpecialUsableGroup,
		GroupMaxConcurrency:     groupMaxConcurrencyMap,
		GroupRatio:              groupRatioMap,
		GroupGroupRatio:         groupGroupRatioMap,
	}

	config.GlobalConfig.Register("group_ratio_setting", &groupRatioSetting)
}

func GetGroupRatioSetting() *GroupRatioSetting {
	if groupRatioSetting.GroupSpecialUsableGroup == nil {
		groupRatioSetting.GroupSpecialUsableGroup = types.NewRWMap[string, map[string]string]()
		groupRatioSetting.GroupSpecialUsableGroup.AddAll(defaultGroupSpecialUsableGroup)
	}
	if groupRatioSetting.GroupMaxConcurrency == nil {
		groupRatioSetting.GroupMaxConcurrency = groupMaxConcurrencyMap
	}
	return &groupRatioSetting
}

// groupMaxConcurrencyLive returns the map the option layer actually writes
// into. The registered setting owns the map after startup, so reads must
// follow it instead of a possibly stale package-level map.
func groupMaxConcurrencyLive() *types.RWMap[string, int] {
	if live := groupRatioSetting.GroupMaxConcurrency; live != nil {
		return live
	}
	return groupMaxConcurrencyMap
}

func GetGroupRatioCopy() map[string]float64 {
	return groupRatioMap.ReadAll()
}

func ContainsGroupRatio(name string) bool {
	_, ok := groupRatioMap.Get(name)
	return ok
}

func GroupRatio2JSONString() string {
	return groupRatioMap.MarshalJSONString()
}

func UpdateGroupRatioByJSONString(jsonStr string) error {
	return types.LoadFromJsonString(groupRatioMap, jsonStr)
}

func GetGroupRatio(name string) float64 {
	ratio, ok := groupRatioMap.Get(name)
	if !ok {
		common.SysLog(common.LogText("group ratio not found: %s", name))
		return 1
	}
	return ratio
}

func GetGroupGroupRatio(userGroup, usingGroup string) (float64, bool) {
	gp, ok := groupGroupRatioMap.Get(userGroup)
	if !ok {
		return -1, false
	}
	ratio, ok := gp[usingGroup]
	if !ok {
		return -1, false
	}
	return ratio, true
}

func GroupGroupRatio2JSONString() string {
	return groupGroupRatioMap.MarshalJSONString()
}

func UpdateGroupGroupRatioByJSONString(jsonStr string) error {
	return types.LoadFromJsonString(groupGroupRatioMap, jsonStr)
}

func CheckGroupRatio(jsonStr string) error {
	checkGroupRatio := make(map[string]float64)
	err := json.Unmarshal([]byte(jsonStr), &checkGroupRatio)
	if err != nil {
		return err
	}
	for name, ratio := range checkGroupRatio {
		if ratio < 0 {
			return errors.New("group ratio must be not less than 0: " + name)
		}
	}
	return nil
}

func GetGroupMaxConcurrencyCopy() map[string]int {
	return groupMaxConcurrencyLive().ReadAll()
}

// GetGroupMaxConcurrency returns the per-user concurrency limit for a group.
// A missing entry or a non-positive value means the group is unlimited.
func GetGroupMaxConcurrency(group string) int {
	if strings.TrimSpace(group) == "" {
		return 0
	}
	limit, ok := groupMaxConcurrencyLive().Get(group)
	if !ok || limit <= 0 {
		return 0
	}
	return limit
}

func GroupMaxConcurrency2JSONString() string {
	return groupMaxConcurrencyLive().MarshalJSONString()
}

func UpdateGroupMaxConcurrencyByJSONString(jsonStr string) error {
	if err := CheckGroupMaxConcurrency(jsonStr); err != nil {
		return err
	}
	live := groupMaxConcurrencyLive()
	if err := types.LoadFromJsonString(live, jsonStr); err != nil {
		return err
	}
	groupRatioSetting.GroupMaxConcurrency = live
	return nil
}

// CheckGroupMaxConcurrency validates a group -> per-user concurrency map.
// Negative limits are rejected; zero or a missing entry means unlimited.
func CheckGroupMaxConcurrency(jsonStr string) error {
	limits := make(map[string]int)
	if err := json.Unmarshal([]byte(jsonStr), &limits); err != nil {
		return err
	}
	if limits == nil {
		return errors.New("group max concurrency must be a JSON object")
	}
	for name, limit := range limits {
		if strings.TrimSpace(name) == "" {
			return errors.New("group name must not be empty")
		}
		if limit < 0 {
			return errors.New("group max concurrency must be not less than 0: " + name)
		}
	}
	return nil
}
