package ratio_setting

import (
	"testing"

	"github.com/stretchr/testify/require"
)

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
