package main

import (
	"log"
	"os"
)

// Small leveled logger used by the server. It's intentionally minimal and
// dependency-free so it's easy to read and modify for the lab.
type LogLevel int

const (
	DEBUG LogLevel = iota
	INFO
	ERROR
)

type Logger struct {
	level LogLevel
	dbg   *log.Logger
	inf   *log.Logger
	err   *log.Logger
}

func NewLogger(level LogLevel) *Logger {
	flags := log.LstdFlags | log.Lmicroseconds
	return &Logger{
		level: level,
		dbg:   log.New(os.Stdout, "[DEBUG] ", flags),
		inf:   log.New(os.Stdout, "[INFO]  ", flags),
		err:   log.New(os.Stderr, "[ERROR] ", flags),
	}
}

func (l *Logger) Debugf(format string, v ...interface{}) {
	if l.level <= DEBUG {
		l.dbg.Printf(format, v...)
	}
}

func (l *Logger) Infof(format string, v ...interface{}) {
	if l.level <= INFO {
		l.inf.Printf(format, v...)
	}
}

func (l *Logger) Errorf(format string, v ...interface{}) {
	if l.level <= ERROR {
		l.err.Printf(format, v...)
	}
}

func (l *Logger) Fatalf(format string, v ...interface{}) {
	l.err.Fatalf(format, v...)
}

// package-level logger (change level here if desired)
var logger = NewLogger(DEBUG)
