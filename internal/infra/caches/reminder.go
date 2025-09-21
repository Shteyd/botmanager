package caches

import (
	"github.com/google/uuid"
)

type ReminderCache struct {
	cache *BasicCache[uuid.UUID, int64]
}

func NewReminderCache() *ReminderCache {
	return &ReminderCache{
		cache: NewBasicCache[uuid.UUID, int64](),
	}
}

func (c *ReminderCache) AddReminder(reminderID uuid.UUID, jobID int64) {
	c.cache.Put(reminderID, jobID)
}

func (c *ReminderCache) DelReminder(reminderID uuid.UUID) {
	c.cache.Remove(reminderID)
}

func (c *ReminderCache) GetReminder(reminderID uuid.UUID) (int64, bool) {
	return c.cache.Get(reminderID)
}
