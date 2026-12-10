package ratio_setting

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/QuantumNous/new-api/setting/config"
)

// The option layer writes the persisted JSON into the registered
// GroupRatioSetting, so the limiter and the usage snapshot must read that same
// map. A regression here silently disables both without failing any other
// test.
func TestGroupMaxConcurrencyOptionUpdateReachesLimiter(t *testing.T) {
	original := GroupMaxConcurrency2JSONString()
	t.Cleanup(func() {
		require.NoError(t, UpdateGroupMaxConcurrencyByJSONString(original))
	})

	registered := config.GlobalConfig.Get("group_ratio_setting")
	require.NotNil(t, registered)

	// Mirrors model.handleConfigUpdate for
	// "group_ratio_setting.group_max_concurrency".
	require.NoError(t, config.UpdateConfigFromMap(registered, map[string]string{
		"group_max_concurrency": `{"vip":3}`,
	}))

	require.Equal(t, 3, GetGroupMaxConcurrency("vip"))
	require.Equal(t, 3, GetGroupMaxConcurrencyCopy()["vip"])
}

func TestGroupMaxConcurrencySettingRoundTrip(t *testing.T) {
	original := GroupMaxConcurrency2JSONString()
	t.Cleanup(func() {
		require.NoError(t, UpdateGroupMaxConcurrencyByJSONString(original))
	})

	require.NoError(t, UpdateGroupMaxConcurrencyByJSONString(`{"vip":4,"default":0}`))
	require.Equal(t, 4, GetGroupMaxConcurrency("vip"))
	require.Equal(t, 0, GetGroupMaxConcurrency("default"))
	require.Equal(t, 0, GetGroupMaxConcurrency("missing"))

	limits := GetGroupMaxConcurrencyCopy()
	require.Equal(t, 4, limits["vip"])
	require.Equal(t, 0, limits["default"])
}

func TestGroupMaxConcurrencySettingValidation(t *testing.T) {
	original := GroupMaxConcurrency2JSONString()
	t.Cleanup(func() {
		require.NoError(t, UpdateGroupMaxConcurrencyByJSONString(original))
	})
	require.NoError(t, UpdateGroupMaxConcurrencyByJSONString(`{"vip":2}`))

	require.Error(t, CheckGroupMaxConcurrency(`not json`))
	require.Error(t, CheckGroupMaxConcurrency(`null`))
	require.Error(t, CheckGroupMaxConcurrency(`{"vip":-1}`))
	require.Error(t, CheckGroupMaxConcurrency(`{"":2}`))
	require.NoError(t, CheckGroupMaxConcurrency(`{"vip":0}`))

	require.Error(t, UpdateGroupMaxConcurrencyByJSONString(`{"vip":-1}`))
	require.Equal(t, 2, GetGroupMaxConcurrency("vip"), "invalid updates must not change the live setting")
}
