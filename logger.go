package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/fsnotify/fsnotify"
)

func logger(eventChan <-chan FileEvent) {
	logFile, err := os.OpenFile("filewatcher.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatal("cannot open log file:", err)
	}
	defer logFile.Close()

	for event := range eventChan {
		var action string
		switch event.Op {
		case fsnotify.Create:
			action = "created"
		case fsnotify.Write:
			action = "modified"
		case fsnotify.Remove:
			action = "removed"
		default:
			action = "unknown"
		}

		logEntry := fmt.Sprintf("%s - %s: %s\n", time.Now().Format("2006-01-02 15:04:05"), action, event.Path)
		logFile.WriteString(logEntry)
		logFile.Sync()
	}
}