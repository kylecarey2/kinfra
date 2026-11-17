package logger

import (
	"encoding/base64"
	"fmt"
	"os"
	"strings"
)

var Verbose bool

func Info(message string)    { print("[!]", "34", message) }
func Success(message string) { print("[S]", "32", message) }
func Warn(message string)    { print("[W]", "33", message) }

func Debug(message string) {
	if Verbose && strings.TrimSpace(message) != "" {
		Info(strings.TrimSpace(message))
	}
}

func Error(message string, err error) {
	if err != nil {
		message += "\n    - " + strings.ReplaceAll(err.Error(), "\n", "\n  ")
	}
	print("[X]", "31", message)
}

func print(prefix, color, message string) {
	if pat := os.Getenv("KINFRA_GITHUB_PAT"); pat != "" {
		encoded := base64.StdEncoding.EncodeToString([]byte("x-access-token:" + pat))
		message = strings.ReplaceAll(message, encoded, "[REDACTED]")
		message = strings.ReplaceAll(message, pat, "[REDACTED]")
	}
	if term := os.Getenv("TERM"); term != "" && term != "dumb" && os.Getenv("NO_COLOR") == "" {
		prefix = "\033[" + color + "m" + prefix + "\033[0m"
	}
	fmt.Fprintln(os.Stderr, prefix+" "+message)
}
