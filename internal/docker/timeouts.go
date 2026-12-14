package docker

import "time"

const (
	deployTimeout       = 15 * time.Minute
	caddyStartupTimeout = 5 * time.Minute
	operationTimeout    = time.Minute
	commandWaitDelay    = 5 * time.Second
)
