package controller

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUpdateOptionRejectsInvalidRegistrationSchedule(t *testing.T) {
	tests := []struct {
		name      string
		value     string
		errorText string
	}{
		{
			name:      "invalid json",
			value:     `{`,
			errorText: "registration schedule must be a JSON object",
		},
		{
			name:      "start without end",
			value:     `{"start_time":"09:00"}`,
			errorText: "start time and end time must be set together",
		},
		{
			name:      "invalid timezone",
			value:     `{"timezone":"Not/AZone","start_time":"09:00","end_time":"18:00"}`,
			errorText: "invalid timezone",
		},
		{
			name:      "weekday out of range",
			value:     `{"weekdays":[8]}`,
			errorText: "weekday must be between 0 (Sunday) and 6 (Saturday)",
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			body, err := common.Marshal(OptionUpdateRequest{
				Key:   "register_setting.schedule",
				Value: testCase.value,
			})
			require.NoError(t, err)
			recorder := httptest.NewRecorder()
			context, _ := gin.CreateTestContext(recorder)
			context.Request = httptest.NewRequest(http.MethodPut, "/api/option/", strings.NewReader(string(body)))

			UpdateOption(context)

			assert.Equal(t, http.StatusOK, recorder.Code)
			assert.Contains(t, recorder.Body.String(), `"success":false`)
			assert.Contains(t, recorder.Body.String(), testCase.errorText)
		})
	}
}
