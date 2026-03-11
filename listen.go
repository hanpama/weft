package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

func runListen(channel, name string) {
	path := channelPath(channel)
	os.MkdirAll(filepath.Dir(path), 0700)

	// Read existing events to find unread messages
	events := readEvents(path)
	unread := unreadMessages(events, name)

	// If unread messages exist, print them and record read marker
	if len(unread) > 0 {
		for _, e := range unread {
			fmt.Printf("%s: %s\n", e.From, e.Body)
		}
		writeReadMarker(path, name)
		return
	}

	// No unread — block and wait for next message from others
	f, err := os.OpenFile(path, os.O_RDONLY|os.O_CREATE, 0644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	defer f.Close()

	// Seek to end
	f.Seek(0, 2)

	var buf []byte
	tmp := make([]byte, 4096)

	for {
		n, _ := f.Read(tmp)
		if n > 0 {
			buf = append(buf, tmp[:n]...)
			for {
				idx := indexOf(buf, '\n')
				if idx < 0 {
					break
				}
				line := buf[:idx]
				buf = buf[idx+1:]

				var e event
				if json.Unmarshal(line, &e) != nil || e.From == name || e.isRead() {
					continue
				}
				fmt.Printf("%s: %s\n", e.From, e.Body)
				writeReadMarker(path, name)
				return
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func indexOf(b []byte, c byte) int {
	for i, v := range b {
		if v == c {
			return i
		}
	}
	return -1
}

func writeReadMarker(path, name string) {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return
	}
	defer f.Close()

	syscall.Flock(int(f.Fd()), syscall.LOCK_EX)
	defer syscall.Flock(int(f.Fd()), syscall.LOCK_UN)

	marker := event{
		From: name,
		Ts:   time.Now().Format(time.RFC3339),
	}
	data, _ := json.Marshal(marker)
	data = append(data, '\n')
	f.Write(data)
}
