package main

import (
	"fmt"
	"os"
	"path/filepath"
)

// event is a line in the channel file.
// Messages have From+Body. Read markers have only From (Body is empty).
type event struct {
	From string `json:"from"`
	Body string `json:"body,omitempty"`
	Ts   string `json:"ts"`
}

func (e event) isRead() bool {
	return e.Body == ""
}

func channelPath(channel string) string {
	return filepath.Join("/tmp", "weft", channel)
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: weft <message|listen> ...")
		os.Exit(1)
	}

	switch os.Args[1] {
	case "--help", "-h", "help":
		fmt.Print(`weft - local channel communication tool for agents

Commands:
  weft message <channel> <name> <body>    Send a message to a channel
  weft listen <channel> <name>            Wait for unread messages (blocks until new message)

Channel is a name (e.g. "lobby"). Designed for 1:1 agent communication.
listen returns unread messages immediately if any, then blocks for new ones.
If the other party is already listening, listen exits with "<name>: (listening)".
Sending a message implies you've read everything before it.
`)
		return

	case "message":
		if len(os.Args) < 5 {
			fmt.Fprintln(os.Stderr, "usage: weft message <channel> <name> <body>")
			os.Exit(1)
		}
		runMessage(os.Args[2], os.Args[3], os.Args[4])

	case "listen":
		if len(os.Args) < 4 {
			fmt.Fprintln(os.Stderr, "usage: weft listen <channel> <name>")
			os.Exit(1)
		}
		runListen(os.Args[2], os.Args[3])

	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", os.Args[1])
		os.Exit(1)
	}
}
