package main

import (
	"errors"
	"os"
	"strconv"
	"strings"

	"github.com/ankit-sharma8512/doit/internal/store"
	"github.com/ankit-sharma8512/doit/internal/task"
)

func Add(store store.Store) (task.Tasks, error) {
	if len(os.Args) <= 2 {
		return nil, errors.New("Invalid usage of add")
	}

	task := strings.Join(os.Args[2:], " ")

	if task == "" {
		return nil, errors.New("Invalid task string")
	}

	tasks, err := store.Load()

	if err != nil {
		return nil, err
	}

	tasks.Add(task)

	err = store.Save(tasks)
	if err != nil {
		return nil, err
	}

	return tasks, nil
}

func Delete(store store.Store) (task.Tasks, error) {
	if len(os.Args) <= 2 {
		return nil, errors.New("Invalid usage of delete")
	}

	index, err := strconv.Atoi(os.Args[2])

	if err != nil {
		return nil, err
	}

	tasks, err := store.Load()

	if err != nil {
		return nil, err
	}

	if index <= 0 || index > len(tasks) {
		return nil, errors.New("Task Index out of bounds")
	}

	tasks.Delete(index - 1)

	err = store.Save(tasks)
	if err != nil {
		return nil, err
	}

	return tasks, nil
}

func Complete(store store.Store) (task.Tasks, error) {
	if len(os.Args) <= 2 {
		return nil, errors.New("Invalid usage of complete")
	}

	index, err := strconv.Atoi(os.Args[2])

	if err != nil {
		return nil, err
	}

	tasks, err := store.Load()

	if err != nil {
		return nil, err
	}

	if index <= 0 || index > len(tasks) {
		return nil, errors.New("Task Index out of bounds")
	}

	tasks.Complete(index - 1)

	err = store.Save(tasks)
	if err != nil {
		return nil, err
	}

	return tasks, nil
}
