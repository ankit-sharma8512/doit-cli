package main

import (
	"fmt"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"
	"github.com/ankit-sharma8512/doit/internal/style"
	"github.com/ankit-sharma8512/doit/internal/task"
)

func Header() string {
	return style.Title.Italic(true).Render("DoIt: a simple todo CLI")
}

func Usage() string {
	return style.Accent.Render("Usage - doit <command> [args]")
}

func Commands() string {
	command := func(cmd, desc string) string {
		return fmt.Sprintf("%v %v", style.Command.Width(24).Render(cmd), style.Accent.Render(desc))
	}

	commands := []string{
		command("\tadd <task>", "Adds a new task"),
		command("\tlist", "Lists all tasks"),
		command("\tcomplete <index>", "Completes a task"),
		command("\tdelete <index>", "Deletes a task"),
		command("\thelp", "Print help"),
	}

	body := strings.Join(commands, "\n")
	return body
}

func Task(task task.Task, index int) []string {
	taskString := make([]string, 5)

	taskString[0] = style.Accent.Render(strconv.Itoa(index + 1))
	taskString[1] = strings.ToUpper(task.Title)
	if task.IsCompleted {
		taskString[2] = style.Success.Render("Y")
	} else {
		taskString[2] = style.Error.Render("N")
	}
	taskString[3] = task.CreatedAt.Format("2006-01-02 15:04:05")

	if task.CompletedAt.IsZero() {
		taskString[4] = style.Accent.Render("-")
	} else {
		taskString[4] = task.CompletedAt.Format("2006-01-02 15:04:05")
	}

	return taskString
}

func PrintUsage() {
	header := Header()
	usage := Usage()
	commands := Commands()

	box := lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		Padding(0, 1).
		Width(55).
		Render(header + "\n\n" + usage + "\n\nCommands:\n" + commands)

	lipgloss.Println(box)
}

func PrintError(err error) {
	errString := style.Error.Italic(true).Render("Error: " + err.Error())
	usage := Usage()
	commands := Commands()

	box := lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		Padding(0, 1).
		Width(55).
		Render(errString + "\n\n" + usage + "\n\nCommands:\n" + commands)

	lipgloss.Println(box)
}

func PrintTasks(tasks task.Tasks) {

	t := table.New().
		Border(lipgloss.NormalBorder()).
		BorderStyle(style.Title).
		StyleFunc(func(row, col int) lipgloss.Style {
			switch {
			case row == table.HeaderRow:
				return style.Title.Bold(true).Align(lipgloss.Center)
			case col == 0, col == 2, col == 3, col == 4:
				return lipgloss.NewStyle().Align(lipgloss.Center)
			default:
				return lipgloss.NewStyle().Padding(0, 2)
			}
		}).
		Headers("INDEX", "TITLE", "COMPLETED", "CREATED AT", "COMPLETED AT")

	for index, task := range tasks {
		t.Row(Task(task, index)...)
	}

	lipgloss.Println(t)
}
