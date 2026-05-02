package executor

import (
	"context"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"

	"command-exporter/internal/config"
)

type ExecutionResult struct {
	Value float64
	Error error
}

func ExecuteProfile(ctx context.Context, profile config.ProfileConfig) ExecutionResult {
	timeout := 5 * time.Second
	if profile.Timeout != "" {
		if d, err := time.ParseDuration(profile.Timeout); err == nil {
			timeout = d
		}
	}

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, profile.Command, profile.Args...)
	output, err := cmd.CombinedOutput()

	res := ExecutionResult{}

	switch profile.OutputParsing.Type {
	case "exit_code":
		if err == nil {
			res.Value = 1
		} else {
			res.Value = 0
		}
	case "regex":
		if err != nil {
			res.Error = err
			return res
		}
		re, err := regexp.Compile(profile.OutputParsing.Regex)
		if err != nil {
			res.Error = err
			return res
		}
		matches := re.FindStringSubmatch(string(output))
		if len(matches) < 2 {
			res.Error = fmt.Errorf("regex did not match any value in output")
			return res
		} else {
			val, err := strconv.ParseFloat(strings.TrimSpace(matches[1]), 64)
			if err != nil {
				res.Error = err
			} else {
				res.Value = val
			}
		}
	case "raw":
		if err != nil {
			res.Error = err
			return res
		}
		val, err := strconv.ParseFloat(strings.TrimSpace(string(output)), 64)
		if err != nil {
			res.Error = err
		} else {
			res.Value = val
		}
	default:
		if err != nil {
			res.Error = err
		} else {
			res.Value = 1 // Default to success if no parser
		}
	}

	return res
}
