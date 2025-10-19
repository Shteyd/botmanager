package bot

type uniqueKey string

const (
	uniqueKeyUnspecified    uniqueKey = ""
	uniqueKeyReminder       uniqueKey = "reminder"
	uniqueKeyReminderDelete uniqueKey = "reminder_delete"
	uniqueKeyReminderBack   uniqueKey = "reminder_back"
	uniqueKeyReminderSkip   uniqueKey = "reminder_skip"
	uniqueKeyReminderCancel uniqueKey = "reminder_cancel"
)

func (k uniqueKey) String() string { return string(k) }

func (k uniqueKey) Is(key uniqueKey) bool { return k == key }

func (k uniqueKey) Validate() bool {
	_, found := map[uniqueKey]struct{}{
		uniqueKeyReminder:       {},
		uniqueKeyReminderDelete: {},
		uniqueKeyReminderBack:   {},
		uniqueKeyReminderSkip:   {},
		uniqueKeyReminderCancel: {},
	}[k]

	return found
}
