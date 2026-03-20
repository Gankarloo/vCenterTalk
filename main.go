package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/Gankarloo/vCenterTalk/internal/config"
	"github.com/Gankarloo/vCenterTalk/pkg/keyboard"
	"github.com/Gankarloo/vCenterTalk/pkg/vsphere"
)

func main() {
	urlFlag := flag.String("url", "", "vCenter server URL")
	usernameFlag := flag.String("username", "", "vCenter username")
	passwordFlag := flag.String("password", "", "vCenter password")
	vmFlag := flag.String("vm", "", "Name of the target VM")
	messageFlag := flag.String("message", "", "Message to send as keystrokes")
	fileFlag := flag.String("file", "", "Path to file whose contents to send as keystrokes")
	interactiveFlag := flag.Bool("i", false, "Read input interactively from stdin until Ctrl+D")
	flag.Parse()

	// Detect piped stdin
	stdinPiped := false
	if fi, err := os.Stdin.Stat(); err == nil {
		stdinPiped = fi.Mode()&os.ModeCharDevice == 0
	}

	flags := config.Flags{
		URL:         *urlFlag,
		Username:    *usernameFlag,
		Password:    *passwordFlag,
		VM:          *vmFlag,
		Message:     *messageFlag,
		File:        *fileFlag,
		Stdin:       stdinPiped,
		Interactive: *interactiveFlag,
	}

	envVars := config.EnvVars{
		URL:      os.Getenv("VCENTER_URL"),
		Username: os.Getenv("VCENTER_USERNAME"),
		Password: os.Getenv("VCENTER_PASSWORD"),
	}

	cfg, err := config.ResolveConfig(flags, envVars)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// Determine the text to send based on input mode
	var text string
	switch cfg.InputMode {
	case "message":
		text = keyboard.ProcessEscapes(cfg.Message)
	case "file":
		content, err := os.ReadFile(cfg.File)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading file: %v\n", err)
			os.Exit(1)
		}
		text = string(content)
	case "pipe":
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading stdin: %v\n", err)
			os.Exit(1)
		}
		text = string(data)
	case "interactive":
		fmt.Fprintln(os.Stderr, "Type your message (Ctrl+D to send):")
		var err error
		text, err = keyboard.ReadInteractiveInput(os.Stdin)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading input: %v\n", err)
			os.Exit(1)
		}
	}

	ctx := context.Background()

	// Connect to vCenter
	client, err := vsphere.NewClient(ctx, cfg.URL, cfg.Username, cfg.Password, true)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error connecting to vCenter: %v\n", err)
		os.Exit(1)
	}
	defer client.Logout(ctx)

	// Find the VM
	vm, err := vsphere.FindVM(ctx, client, cfg.VM)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// Send keystrokes
	err = keyboard.SendString(ctx, vm, text)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error sending keystrokes: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Successfully sent %d characters to VM %q\n", len(text), cfg.VM)
}
