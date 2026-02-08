package docker

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/docker/docker/api/types"

	"ffmpeg-bot/pkg/logger"
)

type ProgressCallback func(progress Progress)

type Progress struct {
	Frame     int     `json:"frame"`
	FPS       float64 `json:"fps"`
	Time      string  `json:"time"`
	Size      string  `json:"size"`
	Bitrate   string  `json:"bitrate"`
	Speed     string  `json:"speed"`
	Percent   float64 `json:"percent,omitempty"`
}

var (
	frameRegex   = regexp.MustCompile(`frame=\s*(\d+)`)
	fpsRegex     = regexp.MustCompile(`fps=\s*([\d.]+)`)
	timeRegex    = regexp.MustCompile(`time=\s*([\d:\.]+)`)
	sizeRegex    = regexp.MustCompile(`size=\s*(\S+)`)
	bitrateRegex = regexp.MustCompile(`bitrate=\s*(\S+)`)
	speedRegex   = regexp.MustCompile(`speed=\s*(\S+)`)
)

func (c *Client) ExecuteCommand(ctx context.Context, containerID, command string, timeout time.Duration, callback ProgressCallback) (string, error) {
	logger.Info().
		Str("container_id", containerID).
		Str("command", command).
		Msg("Executing FFmpeg command")

	// Create exec instance
	execConfig := types.ExecConfig{
		Cmd:          []string{"sh", "-c", command},
		AttachStdout: true,
		AttachStderr: true,
	}

	execID, err := c.cli.ContainerExecCreate(ctx, containerID, execConfig)
	if err != nil {
		return "", fmt.Errorf("failed to create exec: %w", err)
	}

	// Attach to exec
	resp, err := c.cli.ContainerExecAttach(ctx, execID.ID, types.ExecStartCheck{})
	if err != nil {
		return "", fmt.Errorf("failed to attach to exec: %w", err)
	}
	defer resp.Close()

	// Create timeout context
	timeoutCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	// Read output and parse progress
	outputChan := make(chan string, 1)
	errChan := make(chan error, 1)

	go func() {
		output, err := c.readExecOutput(resp.Reader, callback)
		if err != nil {
			errChan <- err
			return
		}
		outputChan <- output
	}()

	// Wait for completion or timeout
	select {
	case <-timeoutCtx.Done():
		return "", fmt.Errorf("command execution timeout after %v", timeout)
	case err := <-errChan:
		return "", err
	case output := <-outputChan:
		// Check exec exit code
		inspect, err := c.cli.ContainerExecInspect(ctx, execID.ID)
		if err != nil {
			return output, fmt.Errorf("failed to inspect exec: %w", err)
		}

		if inspect.ExitCode != 0 {
			return output, fmt.Errorf("command failed with exit code %d: %s", inspect.ExitCode, output)
		}

		logger.Info().
			Str("container_id", containerID).
			Msg("Command executed successfully")

		return output, nil
	}
}

func (c *Client) readExecOutput(reader io.Reader, callback ProgressCallback) (string, error) {
	var output strings.Builder
	scanner := bufio.NewScanner(reader)

	for scanner.Scan() {
		line := scanner.Text()
		output.WriteString(line)
		output.WriteString("\n")

		// Parse progress from FFmpeg output
		if callback != nil {
			progress := parseProgress(line)
			if progress.Frame > 0 {
				callback(progress)
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return output.String(), fmt.Errorf("error reading output: %w", err)
	}

	return output.String(), nil
}

func parseProgress(line string) Progress {
	progress := Progress{}

	if matches := frameRegex.FindStringSubmatch(line); len(matches) > 1 {
		progress.Frame, _ = strconv.Atoi(strings.TrimSpace(matches[1]))
	}

	if matches := fpsRegex.FindStringSubmatch(line); len(matches) > 1 {
		progress.FPS, _ = strconv.ParseFloat(strings.TrimSpace(matches[1]), 64)
	}

	if matches := timeRegex.FindStringSubmatch(line); len(matches) > 1 {
		progress.Time = strings.TrimSpace(matches[1])
	}

	if matches := sizeRegex.FindStringSubmatch(line); len(matches) > 1 {
		progress.Size = strings.TrimSpace(matches[1])
	}

	if matches := bitrateRegex.FindStringSubmatch(line); len(matches) > 1 {
		progress.Bitrate = strings.TrimSpace(matches[1])
	}

	if matches := speedRegex.FindStringSubmatch(line); len(matches) > 1 {
		progress.Speed = strings.TrimSpace(matches[1])
	}

	return progress
}
