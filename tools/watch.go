package tools

import (
	"time"

	"github.com/sinadarbouy/mcp-nats/tools/common"
)

func watchTimeoutFromArgs(args map[string]interface{}) (time.Duration, error) {
	raw, _ := args["timeout"].(string)
	return common.ParseWatchTimeout(raw)
}
