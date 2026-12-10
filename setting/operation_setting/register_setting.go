package operation_setting

import (
	"time"

	"github.com/QuantumNous/new-api/setting/config"
)

// RegisterSetting 限制新用户注册的重复时间窗口。
// Schedule 为空表示管理员开关是唯一条件；窗口之外注册一律拒绝。
type RegisterSetting struct {
	Schedule *TimeWindowSchedule `json:"schedule"`
}

var registerSetting = RegisterSetting{}

func init() {
	config.GlobalConfig.Register("register_setting", &registerSetting)
}

// IsRegisterAllowedAt reports whether new registrations are allowed at now.
// A nil or empty window always allows registration; an unusable stored window
// blocks it, so a broken config never opens registration outside its intent.
func IsRegisterAllowedAt(now time.Time) bool {
	return registerSetting.Schedule.IsActiveAt(now)
}

// IsRegisterAllowedNow reports whether new registrations are allowed right now.
func IsRegisterAllowedNow() bool {
	return IsRegisterAllowedAt(time.Now())
}
