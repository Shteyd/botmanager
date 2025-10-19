package step

import (
	"github.com/Shteyd/botmanager/internal/infra/caches"
)

type UserStep struct {
	// UserID is a unique user identifier in telegram.
	UserID int64
	// Step is a current step of user interaction while creating a reminder.
	Step Step
	// Name is a reminder name.
	Name string
	// Name is a reminder message.
	Message string
	// Timer is a reminder timer in CRON format.
	Timer string
	// Description is a reminder description (optional).
	Description string
}

func (s UserStep) Action() string {
	return s.Step.Action()
}

func (s UserStep) NextStep() Step {
	return s.Step.NextStep()
}

func (s UserStep) PreviousStep() Step {
	return s.Step.PreviousStep()
}

type StepCache struct {
	cache *caches.BasicCache[int64, UserStep]
}

func NewStepCache() *StepCache {
	return &StepCache{
		cache: caches.NewBasicCache[int64, UserStep](),
	}
}

func (c *StepCache) InitStep(userID int64) UserStep {
	const firstStep = StepWaitName

	step := UserStep{
		UserID: userID,
		Step:   firstStep,
	}

	c.cache.Put(userID, step)

	return step
}

func (c *StepCache) PutStep(step UserStep) {
	c.cache.Put(step.UserID, step)
}

// func (c *StepCache) NextStep(userID int64) (step UserStep, found bool) {
// 	step, found = c.cache.Get(userID)
// 	if !found {
// 		return step, found
// 	}

// 	nextStep := step.NextStep()
// 	step.Step = nextStep

// 	c.cache.Put(userID, step)

// 	return step, true
// }

func (c *StepCache) PreviousStep(userID int64) (step UserStep, found bool) {
	step, found = c.cache.Get(userID)
	if !found {
		return step, found
	}

	previousStep := step.PreviousStep()
	step.Step = previousStep

	c.cache.Put(userID, step)

	return step, true
}

func (c *StepCache) GetStep(userID int64) (UserStep, bool) {
	return c.cache.Get(userID)
}

func (c *StepCache) CompliteStep(userID int64) {
	step, found := c.cache.Get(userID)
	if !found {
		return
	}

	if step.Step != StepWaitComplete {
		return
	}

	c.cache.Remove(userID)
}
