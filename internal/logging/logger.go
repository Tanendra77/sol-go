package logging

import (
	"sync"
	"time"
)

type Level string

const (
	LevelDebug Level = "DEBUG"
	LevelInfo  Level = "INFO"
	LevelWarn  Level = "WARN"
	LevelError Level = "ERROR"
)

type Entry struct {
	Time      time.Time `json:"time"`
	Level     Level     `json:"level"`
	Component string    `json:"component"`
	Message   string    `json:"message"`
}

// Logger is a thread-safe bounded ring buffer with fan-out to subscribers.
type Logger struct {
	mu   sync.RWMutex
	cap  int
	buf  []Entry
	subs []func(Entry)
}

func New(capacity int) *Logger {
	if capacity < 1 {
		capacity = 1
	}
	return &Logger{cap: capacity, buf: make([]Entry, 0, capacity)}
}

func (l *Logger) log(level Level, component, msg string) {
	e := Entry{Time: time.Now(), Level: level, Component: component, Message: msg}
	l.mu.Lock()
	if len(l.buf) == l.cap {
		copy(l.buf, l.buf[1:])
		l.buf[len(l.buf)-1] = e
	} else {
		l.buf = append(l.buf, e)
	}
	subs := append([]func(Entry){}, l.subs...)
	l.mu.Unlock()
	for _, s := range subs {
		s(e)
	}
}

func (l *Logger) Debug(component, msg string) { l.log(LevelDebug, component, msg) }
func (l *Logger) Info(component, msg string)  { l.log(LevelInfo, component, msg) }
func (l *Logger) Warn(component, msg string)  { l.log(LevelWarn, component, msg) }
func (l *Logger) Error(component, msg string) { l.log(LevelError, component, msg) }

// Recent returns a copy of the buffered entries, oldest first.
func (l *Logger) Recent() []Entry {
	l.mu.RLock()
	defer l.mu.RUnlock()
	out := make([]Entry, len(l.buf))
	copy(out, l.buf)
	return out
}

// Subscribe registers a callback invoked on every new entry.
func (l *Logger) Subscribe(fn func(Entry)) {
	l.mu.Lock()
	l.subs = append(l.subs, fn)
	l.mu.Unlock()
}
