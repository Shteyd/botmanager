package bot

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestParseCallbackData(t *testing.T) {
	t.Helper()
	t.Parallel()

	testCases := []struct {
		name         string
		callbackData string
		want         callbackData
		wantErr      error
	}{
		{
			name:         "only unique key in callback data",
			callbackData: "\freminder",
			want: callbackData{
				unique:     uniqueKeyReminder,
				reminderID: uuid.Nil,
			},
			wantErr: nil,
		},
		{
			name:         "parse cancel callback data",
			callbackData: "\freminder_cancel",
			want: callbackData{
				unique:     uniqueKeyReminderCancel,
				reminderID: uuid.Nil,
			},
			wantErr: nil,
		},
		{
			name:         "parse reminder callback data",
			callbackData: "\freminder|0199eedd-4271-7e4a-8ba9-7e2a31f2e829",
			want: callbackData{
				unique:     uniqueKeyReminder,
				reminderID: uuid.MustParse("0199eedd-4271-7e4a-8ba9-7e2a31f2e829"),
			},
			wantErr: nil,
		},
		{
			name:         "parse reminder callback data with multiple fields",
			callbackData: "\freminder|0199eedd-4271-7e4a-8ba9-7e2a31f2e829|example",
			want: callbackData{
				unique:     uniqueKeyReminder,
				reminderID: uuid.MustParse("0199eedd-4271-7e4a-8ba9-7e2a31f2e829"),
			},
			wantErr: nil,
		},
		{
			name:         "parse reminder callback data with multiple fields (uuid is last)",
			callbackData: "\freminder|example|0199eedd-4271-7e4a-8ba9-7e2a31f2e829",
			want: callbackData{
				unique:     uniqueKeyReminder,
				reminderID: uuid.MustParse("0199eedd-4271-7e4a-8ba9-7e2a31f2e829"),
			},
			wantErr: nil,
		},
		{
			name:         "bad uuid callback data",
			callbackData: "\freminder|0199eed-d4271-7e4a-8ba9-7e2a31f2e829",
			want: callbackData{
				unique:     uniqueKeyUnspecified,
				reminderID: uuid.Nil,
			},
			wantErr: ErrInvalidCallbackReminderID,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := parseCallbackData(tc.callbackData)
			assert.Equal(t, tc.want, got)
			assert.Equal(t, tc.wantErr, err)
		})
	}
}
