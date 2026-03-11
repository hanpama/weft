package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

func runMessage(channel, name, body string) {
	path := channelPath(channel)
	os.MkdirAll(filepath.Dir(path), 0700)

	// Read existing events to find unread messages
	events := readEvents(path)
	unread := unreadMessages(events, name)

	// Show unread then my message
	for _, e := range unread {
		fmt.Printf("%s: %s\n", e.From, e.Body)
	}

	// Append message
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	defer f.Close()

	syscall.Flock(int(f.Fd()), syscall.LOCK_EX)
	defer syscall.Flock(int(f.Fd()), syscall.LOCK_UN)

	msg := event{
		From: name,
		Body: body,
		Ts:   time.Now().Format(time.RFC3339),
	}
	data, _ := json.Marshal(msg)
	data = append(data, '\n')
	f.Write(data)

	// Echo sent message
	runes := []rune(body)
	if len(runes) > 40 {
		fmt.Printf("%s: %s... (%d chars sent)\n", name, string(runes[:40]), len(runes))
	} else {
		fmt.Printf("%s: %s (%d chars sent)\n", name, body, len(runes))
	}
}
