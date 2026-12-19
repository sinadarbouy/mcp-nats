package tools

import (
	"fmt"
	"strings"
	"time"

	"github.com/sinadarbouy/mcp-nats/tools/common"
)

func stringFromArgs(args map[string]interface{}, key string) (string, bool) {
	raw, ok := args[key]
	if !ok || raw == nil {
		return "", false
	}
	value, ok := raw.(string)
	return value, ok
}

func requiredStringFromArgs(args map[string]interface{}, key string) (string, error) {
	value, ok := stringFromArgs(args, key)
	if !ok || value == "" {
		return "", fmt.Errorf("missing %s", key)
	}
	return value, nil
}

func requiredCLIName(args map[string]interface{}, key string) (string, error) {
	value, err := requiredStringFromArgs(args, key)
	if err != nil {
		return "", err
	}
	if err := rejectFlagLike(key, value); err != nil {
		return "", err
	}
	return value, nil
}

func rejectFlagLike(key, value string) error {
	if strings.HasPrefix(value, "-") {
		return fmt.Errorf("%s must not start with '-'", key)
	}
	return nil
}

func rejectFlagLikeValues(key string, values []string) error {
	for _, value := range values {
		if value == "" {
			return fmt.Errorf("%s must not contain empty values", key)
		}
		if err := rejectFlagLike(key, value); err != nil {
			return err
		}
	}
	return nil
}

func boolFromArgs(args map[string]interface{}, key string) (bool, error) {
	raw, ok := args[key]
	if !ok || raw == nil {
		return false, nil
	}
	value, ok := raw.(bool)
	if !ok {
		return false, fmt.Errorf("%s must be a boolean", key)
	}
	return value, nil
}

func intFromArgs(args map[string]interface{}, key string, fallback int) (int, error) {
	raw, ok := args[key]
	if !ok || raw == nil {
		return fallback, nil
	}
	switch value := raw.(type) {
	case float64:
		if value != float64(int(value)) {
			return 0, fmt.Errorf("%s must be an integer", key)
		}
		return int(value), nil
	case int:
		return value, nil
	case int64:
		return int(value), nil
	default:
		return 0, fmt.Errorf("%s must be an integer", key)
	}
}

func stringSliceFromArgs(args map[string]interface{}, key string) ([]string, error) {
	raw, ok := args[key]
	if !ok || raw == nil {
		return nil, nil
	}
	items, ok := raw.([]interface{})
	if !ok {
		return nil, fmt.Errorf("%s must be an array of strings", key)
	}
	out := make([]string, 0, len(items))
	for _, item := range items {
		value, ok := item.(string)
		if !ok {
			return nil, fmt.Errorf("%s must be an array of strings", key)
		}
		out = append(out, value)
	}
	return out, nil
}

func durationFromArgs(args map[string]interface{}, key, fallback string, max time.Duration) (time.Duration, error) {
	raw, ok := args[key]
	if !ok || raw == nil {
		raw = fallback
	}
	value, ok := raw.(string)
	if !ok {
		return 0, fmt.Errorf("%s must be a duration string such as %q", key, fallback)
	}
	if value == "" {
		value = fallback
	}
	timeout, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("invalid %s %q: %w", key, value, err)
	}
	if timeout <= 0 {
		return 0, fmt.Errorf("%s must be positive", key)
	}
	if max > 0 && timeout > max {
		return 0, fmt.Errorf("%s %s exceeds maximum %s", key, timeout, max)
	}
	return timeout, nil
}

func requireConfirm(args map[string]interface{}) error {
	confirm, err := boolFromArgs(args, "confirm")
	if err != nil {
		return err
	}
	if !confirm {
		return fmt.Errorf("confirm must be true")
	}
	return nil
}

func subjectsFromArgs(args map[string]interface{}) ([]string, error) {
	subjects, err := stringSliceFromArgs(args, "subjects")
	if err != nil {
		return nil, err
	}
	if len(subjects) == 0 {
		return nil, fmt.Errorf("missing subjects")
	}
	if err := rejectFlagLikeValues("subjects", subjects); err != nil {
		return nil, err
	}
	return subjects, nil
}

func appendOptionalStringFlag(cliArgs []string, args map[string]interface{}, key, flag string) ([]string, error) {
	raw, ok := args[key]
	if !ok || raw == nil {
		return cliArgs, nil
	}
	value, ok := raw.(string)
	if !ok {
		return nil, fmt.Errorf("%s must be a string", key)
	}
	if value == "" {
		return cliArgs, nil
	}
	return append(cliArgs, flag+"="+value), nil
}

func appendOptionalIntFlag(cliArgs []string, args map[string]interface{}, key, flag string, min int) ([]string, error) {
	if _, ok := args[key]; !ok || args[key] == nil {
		return cliArgs, nil
	}
	value, err := intFromArgs(args, key, 0)
	if err != nil {
		return nil, err
	}
	if value < min {
		return nil, fmt.Errorf("%s must be >= %d", key, min)
	}
	return append(cliArgs, flag, fmt.Sprintf("%d", value)), nil
}

func clampCount(value, fallback, max int) (int, error) {
	if value == 0 {
		value = fallback
	}
	if value < 0 {
		return 0, fmt.Errorf("count must be positive")
	}
	if value > max {
		return 0, fmt.Errorf("count %d exceeds maximum %d", value, max)
	}
	return value, nil
}

const maxWatchTimeout = common.MaxWatchTimeout
