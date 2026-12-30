package queue

type Queue struct {
	messages []string
}

func NewQueue() *Queue {
	return &Queue{
		messages: make([]string, 0),
	}
}
