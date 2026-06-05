package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/ankit-sharma8512/doit/internal/store"
)

const filename = ".tasks.json"

func main() {
	if len(os.Args) == 1 {
		PrintError(errors.New("Invalid Command"))
		os.Exit(1)
	}

	command := os.Args[1]
	store := store.JsonStore{
		FileName: filename,
	}

	switch command {
	case "help":
		{
			PrintUsage()
			return
		}
	case "list":
		{
			tasks, err := store.Load()
			if err != nil {
				fmt.Printf("%v\n", err)
			}

			PrintTasks(tasks)
		}
	case "add":
		{
			tasks, err := Add(store)

			if err != nil {
				PrintError(err)
				os.Exit(1)
			}

			PrintTasks(tasks)
		}
	case "delete":
		{
			tasks, err := Delete(store)

			if err != nil {
				PrintError(err)
				os.Exit(1)
			}

			PrintTasks(tasks)
		}
	case "complete":
		{
			tasks, err := Complete(store)

			if err != nil {
				PrintError(err)
				os.Exit(1)
			}

			PrintTasks(tasks)
		}
	default:
		{
			PrintError(errors.New("Invalid Command"))
			os.Exit(1)
		}
	}

	os.Exit(0)
}
