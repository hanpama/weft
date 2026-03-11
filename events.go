package main

import (
	"bufio"
	"encoding/json"
	"os"
)

// readEvents reads all events from the channel file.
func readEvents(path string) []event {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()

	var events []event
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		var e event
		if json.Unmarshal(scanner.Bytes(), &e) == nil {
			events = append(events, e)
		}
	}
	return events
}

// unreadMessages returns messages sent by others after name's last activity.
func unreadMessages(events []event, name string) []event {
	// Find index of name's last event (message or read marker)
	lastIdx := -1
	for i, e := range events {
		if e.From == name {
			lastIdx = i
		}
	}

	// Collect messages from others after that point
	var unread []event
	for i := lastIdx + 1; i < len(events); i++ {
		if events[i].From != name && !events[i].isRead() {
			unread = append(unread, events[i])
		}
	}
	return unread
}
