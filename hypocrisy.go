package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
)

// Hypocrisy is not a Quickshell config: it is a program of its own, which takes
// its commands as `hypocrisy TARGET ACTION [ARGUMENT]`.
const hypocrisy = "hypocrisy"

// The Quickshell shells' names for what Hypocrisy calls something else, so the
// same key bindings work with only the config name changed.
var hypocrisyNames = map[[2]string][]string{
	{"osd", "volumeUp"}:         {"volume", "up"},
	{"osd", "volumeDown"}:       {"volume", "down"},
	{"osd", "volumeMuteToggle"}: {"volume", "mute"},
	{"osd", "showVolume"}:       {"volume", "show"},
	{"osd", "brightnessUp"}:     {"brightness", "up"},
	{"osd", "brightnessDown"}:   {"brightness", "down"},
	{"osd", "showBrightness"}:   {"brightness", "show"},
	{"musicpicker", "toggle"}:   {"music", "toggle"},
	{"musicpicker", "open"}:     {"music", "open"},
	{"musicpicker", "close"}:    {"music", "close"},
}

// hypocrisyCommand turns the arguments of `qs ipc call` into the command to run.
func hypocrisyCommand(call []string) ([]string, error) {
	switch call[0] {
	case "lockscreen":
		// Its session menu locks with Amorphis too.
		// The same test Hypocrisy uses to choose between them.
		backend := "x11"
		if os.Getenv("WAYLAND_DISPLAY") != "" {
			backend = "wayland"
		}
		return []string{"amorphis", "--backend", backend}, nil
	case "ollamachat":
		return nil, errors.New("Hypocrisy has no AI chat")
	}
	if len(call) >= 2 {
		if words, ok := hypocrisyNames[[2]string{call[0], call[1]}]; ok {
			call = append(append([]string{}, words...), call[2:]...)
		}
	}
	return append([]string{hypocrisy}, call...), nil
}

func callHypocrisy(call []string) {
	command, err := hypocrisyCommand(call)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
	runAttached(command)
}

// runAttached runs a command in this terminal and exits with its code if it fails.
func runAttached(command []string) {
	cmd := exec.Command(command[0], command[1:]...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	err := cmd.Run()
	if err == nil {
		return
	}
	fmt.Printf("Error: %v\n", err)
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() > 0 {
		os.Exit(exit.ExitCode())
	}
	os.Exit(1)
}
