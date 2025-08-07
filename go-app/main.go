package main

import (
	"encoding/json"
	"os"
	"time"
)

type LogEntry struct {
	Level     string `json:"level"`
	Message   string `json:"message"`
	Timestamp string `json:"@timestamp"`
}

func main() {
	logFile, err := os.OpenFile("logs/app.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		panic(err)
	}
	defer logFile.Close()

	encoder := json.NewEncoder(logFile)

	for {
		entry := LogEntry{
			Level:     "info",
			Message:   "Heartbeat from Go app",
			Timestamp: time.Now().Format(time.RFC3339),
		}
		_ = encoder.Encode(entry)
		time.Sleep(3 * time.Second)
	}
}
