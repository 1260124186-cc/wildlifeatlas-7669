package observability

import (
	"encoding/json"
	"log"
	"time"
)

type Logger struct{ logger *log.Logger }

func NewLogger() *Logger { return &Logger{logger: log.Default()} }
func (l *Logger) Event(name string, fields map[string]any) {
	payload := map[string]any{"event": name, "at": time.Now().UTC()}
	for k, v := range fields {
		payload[k] = v
	}
	data, _ := json.Marshal(payload)
	l.logger.Print(string(data))
}
func (l *Logger) Request(method, path string, status int, duration time.Duration) {
	l.Event("http_request", map[string]any{"method": method, "path": path, "status": status, "duration_ms": duration.Milliseconds()})
}
