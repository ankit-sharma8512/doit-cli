package task

import (
	"time"
)

type Task struct {
	Title       string `json:"title"`
	IsCompleted bool   `json:"isCompleted"`

	CreatedAt   time.Time `json:"createdAt"`
	CompletedAt time.Time `json:"completedAt"`
}

type Tasks []Task

func (tasks *Tasks) Add(title string) {
	newTask := Task{
		Title: title,

		CreatedAt:   time.Now(),
		CompletedAt: time.Time{},
	}

	*tasks = append(*tasks, newTask)
}

func (tasks *Tasks) Delete(index int) {
	*tasks = append((*tasks)[:index], (*tasks)[index+1:]...)
}

func (tasks *Tasks) Complete(index int) {
	(*tasks)[index].CompletedAt = time.Now()
	(*tasks)[index].IsCompleted = true
}
