package docker

import (
	"context"
	"fmt"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/mount"
	"github.com/docker/docker/client"

	"ffmpeg-bot/pkg/logger"
)

type ContainerConfig struct {
	SessionID    string
	SessionDir   string
	CPUs         string
	Memory       string
	NetworkMode  string
}

func (c *Client) CreateContainer(ctx context.Context, cfg ContainerConfig) (string, error) {
	containerName := fmt.Sprintf("ffmpeg-%s", cfg.SessionID)

	// Container configuration
	// Override entrypoint since jrottenberg/ffmpeg has ffmpeg as entrypoint
	config := &container.Config{
		Image:      c.image,
		Entrypoint: []string{"/bin/sh"},
		Cmd:        []string{"-c", "sleep infinity"},
		Tty:        false,
	}

	// Host configuration with resource limits
	hostConfig := &container.HostConfig{
		Mounts: []mount.Mount{
			{
				Type:   mount.TypeBind,
				Source: cfg.SessionDir,
				Target: "/workspace",
			},
		},
		Resources: container.Resources{
			NanoCPUs: parseCPUs(cfg.CPUs),
			Memory:   parseMemory(cfg.Memory),
		},
		AutoRemove:  true,
		NetworkMode: container.NetworkMode(cfg.NetworkMode),
	}

	logger.Info().
		Str("session_id", cfg.SessionID).
		Str("name", containerName).
		Msg("Creating FFmpeg container")

	resp, err := c.cli.ContainerCreate(ctx, config, hostConfig, nil, nil, containerName)
	if err != nil {
		return "", fmt.Errorf("failed to create container: %w", err)
	}

	// Start the container
	if err := c.cli.ContainerStart(ctx, resp.ID, container.StartOptions{}); err != nil {
		return "", fmt.Errorf("failed to start container: %w", err)
	}

	logger.Info().
		Str("session_id", cfg.SessionID).
		Str("container_id", resp.ID).
		Msg("Container started successfully")

	return resp.ID, nil
}

func (c *Client) StopContainer(ctx context.Context, containerID string) error {
	timeout := 10 // seconds

	logger.Info().Str("container_id", containerID).Msg("Stopping container")

	err := c.cli.ContainerStop(ctx, containerID, container.StopOptions{
		Timeout: &timeout,
	})
	if err != nil {
		return fmt.Errorf("failed to stop container: %w", err)
	}

	logger.Info().Str("container_id", containerID).Msg("Container stopped")
	return nil
}

func (c *Client) RemoveContainer(ctx context.Context, containerID string) error {
	logger.Info().Str("container_id", containerID).Msg("Removing container")

	err := c.cli.ContainerRemove(ctx, containerID, container.RemoveOptions{
		Force: true,
	})
	if err != nil {
		return fmt.Errorf("failed to remove container: %w", err)
	}

	logger.Info().Str("container_id", containerID).Msg("Container removed")
	return nil
}

func (c *Client) ContainerExists(ctx context.Context, containerID string) (bool, error) {
	_, err := c.cli.ContainerInspect(ctx, containerID)
	if err != nil {
		if client.IsErrNotFound(err) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// Helper functions

func parseCPUs(cpus string) int64 {
	// Convert CPU string (e.g., "2") to nano CPUs
	// 1 CPU = 1e9 nano CPUs
	var count float64 = 2.0 // default
	fmt.Sscanf(cpus, "%f", &count)
	return int64(count * 1e9)
}

func parseMemory(memory string) int64 {
	// Parse memory string (e.g., "2g", "512m")
	var size int64
	var unit string

	if _, err := fmt.Sscanf(memory, "%d%s", &size, &unit); err != nil {
		return 2 * 1024 * 1024 * 1024 // default 2GB
	}

	switch unit {
	case "g", "G":
		return size * 1024 * 1024 * 1024
	case "m", "M":
		return size * 1024 * 1024
	case "k", "K":
		return size * 1024
	default:
		return size
	}
}
