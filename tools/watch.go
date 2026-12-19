package tools

import (
	"fmt"
	"time"

	"github.com/sinadarbouy/mcp-nats/tools/common"
)

func watchTimeoutFromArgs(args map[string]interface{}) (time.Duration, error) {
	raw, ok := args["timeout"]
	if !ok || raw == nil {
		return common.ParseWatchTimeout("")
	}

	timeout, ok := raw.(string)
	if !ok {
		return 0, fmt.Errorf("timeout must be a duration string such as \"5s\"")
	}
	return common.ParseWatchTimeout(timeout)
}
