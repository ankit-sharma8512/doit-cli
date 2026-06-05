package store

import (
	"encoding/json"
	"os"

	"github.com/ankit-sharma8512/doit/internal/task"
)

type JsonStore struct {
	FileName string
}

func (s JsonStore) Load() (task.Tasks, error) {
	data, err := os.ReadFile(s.FileName)

	if err != nil {
		if os.IsNotExist(err) {
			return []task.Task{}, nil
		}

		return nil, err
	}

	var tasks task.Tasks
	if err := json.Unmarshal(data, &tasks); err != nil {
		return nil, err
	}

	return tasks, nil
}

func (s JsonStore) Save(tasks task.Tasks) error {

	data, err := json.Marshal(tasks)

	if err != nil {
		return err
	}

	err = os.WriteFile(s.FileName, data, 0644)

	if err != nil {
		return err
	}

	return nil
}
