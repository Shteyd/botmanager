package step

type Step string

const (
	StepWaitName        Step = "wait_name"
	StepWaitMessage     Step = "wait_message"
	StepWaitTimer       Step = "wait_timer"
	StepWaitDescription Step = "wait_description"
	StepWaitComplete    Step = "wait_complete"
)

func (s Step) Action() string {
	switch s {
	case StepWaitName:
		return "Введите название напоминания:"
	case StepWaitMessage:
		return "Введите текст напоминания:"
	case StepWaitTimer:
		return "Введите время напоминания (в формате крон):"
	case StepWaitDescription:
		return "Введите описание напоминания:"
	default:
		return ""
	}
}

var stepTransitions = map[Step]Step{
	StepWaitName:        StepWaitMessage,
	StepWaitMessage:     StepWaitTimer,
	StepWaitTimer:       StepWaitDescription,
	StepWaitDescription: StepWaitComplete,
}

func (s Step) NextStep() Step {
	step, ok := stepTransitions[s]
	if ok {
		return step
	}

	return StepWaitComplete
}

var stepReverceTransitions = map[Step]Step{
	StepWaitComplete:    StepWaitDescription,
	StepWaitDescription: StepWaitTimer,
	StepWaitTimer:       StepWaitMessage,
	StepWaitMessage:     StepWaitName,
}

func (s Step) PreviousStep() Step {
	step, ok := stepReverceTransitions[s]
	if ok {
		return step
	}

	return StepWaitName
}
