package store

import "github.com/ankit-sharma8512/doit/internal/task"

type Store interface {
	Load() (task.Tasks, error)
	Save(task.Tasks) error
}
