package logger

import (
	"bufio"
	"encoding/base64"
	"fmt"
	"os"
	"strings"
)

var Verbose bool

func Info(message string)    { println("[!]", "34", message) }
func Success(message string) { println("[S]", "32", message) }
func Warn(message string)    { println("[W]", "33", message) }

func Debug(message string) {
	if Verbose && strings.TrimSpace(message) != "" {
		Info(strings.TrimSpace(message))
	}
}

func Error(message string, err error) {
	if err != nil {
		message += "\n    - " + strings.ReplaceAll(err.Error(), "\n", "\n  ")
	}
	println("[X]", "31", message)
}

func Prompt(message string) (string, error) {
	print("[?]", "35", message)
	scanner := bufio.NewScanner(os.Stdin)

	var input string
	if scanner.Scan() {
		input = scanner.Text()
	}

	if err := scanner.Err(); err != nil {
		return "", err
	}

	return input, nil
}

func println(prefix, color, message string) {
	print(prefix, color, message+"\n")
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
	fmt.Fprint(os.Stderr, prefix+" "+message)
}
