package main

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

// levelOrder maps severity names to ranks for minimum-level filtering.
var levelOrder = map[string]int{
	"DEBUG": 0,
	"INFO":  1,
	"WARN":  2,
	"ERROR": 3,
}

// Logger writes structured log lines to a configurable destination.
// Create it with NewLogger and configure it with setter methods before first use.
type Logger struct {
	name      string
	level     string
	output    io.Writer
	addCaller bool
}

// NewLogger returns a Logger with safe defaults.
// Fields can be changed via setters before logging starts.
func NewLogger() *Logger {
	return &Logger{
		name:   "app",
		level:  "INFO",
		output: os.Stdout,
	}
}

// SetName labels log lines with a component name such as "auth" or "payments".
func (l *Logger) SetName(name string) {
	l.name = name
}

// SetLevel controls the minimum severity to print (DEBUG, INFO, WARN, ERROR).
func (l *Logger) SetLevel(level string) {
	l.level = strings.ToUpper(level)
}

// SetOutput redirects log lines to any io.Writer (file, buffer, test spy).
func (l *Logger) SetOutput(w io.Writer) {
	l.output = w
}

// SetAddCaller attaches a caller field to each log line.
func (l *Logger) SetAddCaller(add bool) {
	l.addCaller = add
}

func (l *Logger) log(severity, msg string) {
	// Skip messages ranked below the configured minimum level.
	if levelOrder[severity] < levelOrder[l.level] {
		return
	}
	caller := ""
	if l.addCaller {
		caller = " caller=main.go"
	}
	fmt.Fprintf(l.output, "%s [%s] [%s]%s %s\n",
		time.Now().Format("15:04:05"), l.name, severity, caller, msg)
}

// Debug logs at DEBUG severity (filtered out unless SetLevel("DEBUG") is called).
func (l *Logger) Debug(msg string) { l.log("DEBUG", msg) }

// Info logs a message at INFO severity.
func (l *Logger) Info(msg string) { l.log("INFO", msg) }

// Warn logs a message at WARN severity.
func (l *Logger) Warn(msg string) { l.log("WARN", msg) }

// Error logs a message at ERROR severity.
func (l *Logger) Error(msg string) { l.log("ERROR", msg) }

func main() {
	// Step 1: create with defaults.
	log := NewLogger()
	log.Info("using default logger")

	fmt.Println()

	// Step 2: reconfigure for the auth component.
	// Setters run after creation, so configuration can be conditional or deferred.
	log.SetName("auth")
	log.SetLevel("DEBUG")
	log.SetAddCaller(true)
	log.Debug("checking credentials") // visible because level is DEBUG
	log.Info("user login attempt")
	log.Warn("too many failed attempts")
	log.Error("account locked")

	fmt.Println()

	// Step 3: level filtering -- WARN logger silences DEBUG and INFO.
	warnOnly := NewLogger()
	warnOnly.SetName("payments")
	warnOnly.SetLevel("WARN")
	warnOnly.Debug("processing card")  // filtered: below WARN
	warnOnly.Info("charge succeeded")  // filtered: below WARN
	warnOnly.Warn("high decline rate") // printed
	warnOnly.Error("gateway timeout")  // printed

	fmt.Println()

	// Step 3: redirect output to a string buffer (useful in tests).
	var buf strings.Builder
	testLog := NewLogger()
	testLog.SetName("test")
	testLog.SetOutput(&buf)
	testLog.Info("this goes to the buffer, not stdout")
	fmt.Printf("captured output: %q\n", strings.TrimSpace(buf.String()))
}
