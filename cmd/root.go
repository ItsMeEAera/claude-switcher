package cmd

import (
	"fmt"
	"os"
)

func Execute() {
	args := os.Args[1:]

	if len(args) == 0 {
		runSelector()
		return
	}

	switch args[0] {
	case "add":
		runAdd()
	case "delete", "rm":
		runDelete()
	case "list", "ls":
		runList()
	case "use":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: cw use <profile-name>")
			os.Exit(1)
		}
		runUse(args[1])
	case "check":
		name := ""
		if len(args) > 1 {
			name = args[1]
		}
		runCheck(name)
	case "init":
		shellName := ""
		if len(args) > 1 {
			shellName = args[1]
		}
		runInit(shellName)
	case "help", "--help", "-h":
		printHelp()
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", args[0])
		printHelp()
		os.Exit(1)
	}
}

func printHelp() {
	fmt.Fprintln(os.Stderr, `claude-switcher — manage Claude Code API profiles

Commands:
  cw              interactive TUI (select, add, edit, delete)
  cw add          open TUI in add-profile mode
  cw list         list all profiles
  cw use <name>   switch to a profile directly
  cw check [name] test API connectivity
  cw init         output zsh/bash shell function
  cw init powershell
                  output PowerShell function`)
}
