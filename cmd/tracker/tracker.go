package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	handler "tasktracker/internal"
)

func main() {
	addCmd := flag.NewFlagSet("add", flag.ExitOnError)
	updateCmd := flag.NewFlagSet("update", flag.ExitOnError)
	deleteCmd := flag.NewFlagSet("delete", flag.ExitOnError)
	markInProgressCmd := flag.NewFlagSet("mark-in-progress", flag.ExitOnError)
	markDoneCmd := flag.NewFlagSet("mark-done", flag.ExitOnError)
	listCmd := flag.NewFlagSet("list", flag.ExitOnError)

	if len(os.Args) < 2 {
		fmt.Println("Expected a command")
		os.Exit(1)
	}

	err := handler.InitJson()
	if err != nil {
		fmt.Println("Initializer error:", err)
		os.Exit(1)
	}

	switch os.Args[1] {
	case "add":
		addCmd.Parse(os.Args[2:])
		if addCmd.NArg() < 1 {
			fmt.Println("Please provide task description")
			os.Exit(1)
		}
		description := strings.Join(addCmd.Args(), " ")
		handler.AddTask(description)

	case "update":
		updateCmd.Parse(os.Args[2:])
		if updateCmd.NArg() < 2 {
			fmt.Println("Not enough arguments. Command usage: update {id} {description}")
			os.Exit(1)
		}
		id, err := strconv.Atoi(updateCmd.Arg(0))
		if err != nil {
			fmt.Println("Invalid id")
			os.Exit(1)
		}
		description := updateCmd.Arg(1)
		handler.UpdateTask(id, description)

	case "delete":
		deleteCmd.Parse(os.Args[2:])
		if deleteCmd.NArg() < 1 {
			fmt.Println("Please provide task id")
			os.Exit(1)
		}
		id, err := strconv.Atoi(deleteCmd.Arg(0))
		if err != nil {
			fmt.Println("Invalid id")
			os.Exit(1)
		}
		handler.DeleteTask(id)

	case "mark-in-progress":
		markInProgressCmd.Parse(os.Args[2:])
		if markInProgressCmd.NArg() < 1 {
			fmt.Println("Please provide task id")
			os.Exit(1)
		}
		id, err := strconv.Atoi(markInProgressCmd.Arg(0))
		if err != nil {
			fmt.Println("Invalid id")
			os.Exit(1)
		}
		handler.MarkInProgress(id)

	case "mark-done":
		markDoneCmd.Parse(os.Args[2:])
		if markDoneCmd.NArg() < 1 {
			fmt.Println("Please provide task id")
			os.Exit(1)
		}
		id, err := strconv.Atoi(markDoneCmd.Arg(0))
		if err != nil {
			fmt.Println("Invalid id")
			os.Exit(1)
		}
		handler.MarkDone(id)

	case "list":
		listCmd.Parse(os.Args[2:])
		if listCmd.NArg() < 1 {
			handler.ListTasks(0)
			return
		}

		switch listCmd.Arg(0) {
		case "done":
			fmt.Println("Completed tasks:")
		case "todo":
			fmt.Println("Completed tasks:")
		case "in-progress":
			fmt.Println("Tasks in progress:")
		default:
			fmt.Println("Unknown command. Command usage:\n",
				"list - to view all tasks\n",
				"list done - to view completed tasks\n",
				"list todo - to view tasks to be done\n",
				"list in-progress - to view tasks in progress")
			os.Exit(1)
		}

	default:
		fmt.Println("Unknown command")
		os.Exit(1)
	}

	flag.Parse()
}
