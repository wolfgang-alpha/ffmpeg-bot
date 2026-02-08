package llm

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"ffmpeg-bot/pkg/utils"
)

var (
	ErrNoCommandFound    = errors.New("no FFmpeg command found in response")
	ErrInvalidCommand    = errors.New("invalid or unsafe command")
	ErrDangerousOperator = errors.New("command contains dangerous shell operators")
	ErrInvalidPath       = errors.New("command contains paths outside /workspace/")
	ErrNetworkAccess     = errors.New("command attempts network access")
)

var (
	// Regex to extract FFmpeg commands from LLM response
	// Looks for lines starting with ffmpeg (with optional whitespace)
	commandRegex = regexp.MustCompile(`(?m)^\s*(ffmpeg\s+.+?)$`)

	// Dangerous patterns
	dangerousOperators = []string{";", "|", "&", "$", "`", "$(", "${", ">>", "<<"}
	networkProtocols   = []string{"http://", "https://", "rtmp://", "tcp://", "udp://", "ftp://"}
)

type ValidatedCommand struct {
	Command     string
	Description string
	IsValid     bool
	Error       string
}

func ExtractCommand(llmResponse string) (string, error) {
	// First, try to find command with the regex
	matches := commandRegex.FindAllStringSubmatch(llmResponse, -1)
	if len(matches) > 0 && len(matches[0]) > 1 {
		return strings.TrimSpace(matches[0][1]), nil
	}

	// Fallback: Look for any line containing "ffmpeg" (case-insensitive)
	lines := strings.Split(llmResponse, "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		// Remove markdown code block markers
		trimmed = strings.TrimPrefix(trimmed, "```bash")
		trimmed = strings.TrimPrefix(trimmed, "```sh")
		trimmed = strings.TrimPrefix(trimmed, "```")
		trimmed = strings.TrimSuffix(trimmed, "```")
		trimmed = strings.TrimSpace(trimmed)

		// Check if line starts with ffmpeg
		if strings.HasPrefix(strings.ToLower(trimmed), "ffmpeg ") {
			return trimmed, nil
		}
	}

	return "", ErrNoCommandFound
}

func ValidateCommand(command string) error {
	// Must start with "ffmpeg"
	if !strings.HasPrefix(strings.TrimSpace(command), "ffmpeg") {
		return fmt.Errorf("%w: must start with 'ffmpeg'", ErrInvalidCommand)
	}

	// Check for dangerous shell operators
	if utils.ContainsAny(command, dangerousOperators) {
		return fmt.Errorf("%w: found shell operators", ErrDangerousOperator)
	}

	// Check for network protocols
	lowerCmd := strings.ToLower(command)
	if utils.ContainsAny(lowerCmd, networkProtocols) {
		return fmt.Errorf("%w: network protocols not allowed", ErrNetworkAccess)
	}

	// Validate all file paths
	if err := validatePaths(command); err != nil {
		return err
	}

	return nil
}

func validatePaths(command string) error {
	// Extract potential file paths (anything after -i, before next -, or at end)
	pathRegex := regexp.MustCompile(`(?:^|\s)(/\S+?)(?:\s|$)`)
	matches := pathRegex.FindAllStringSubmatch(command, -1)

	for _, match := range matches {
		if len(match) > 1 {
			path := match[1]
			// Check if it looks like a file path (starts with /)
			if strings.HasPrefix(path, "/") {
				if !utils.IsValidPath(path) {
					return fmt.Errorf("%w: path '%s' is not allowed", ErrInvalidPath, path)
				}
			}
		}
	}

	return nil
}

func ProcessResponse(llmResponse string) (*ValidatedCommand, error) {
	// Extract command
	command, err := ExtractCommand(llmResponse)
	if err != nil {
		return &ValidatedCommand{
			IsValid: false,
			Error:   err.Error(),
		}, err
	}

	// Validate command
	if err := ValidateCommand(command); err != nil {
		return &ValidatedCommand{
			Command: command,
			IsValid: false,
			Error:   err.Error(),
		}, err
	}

	// Command is valid
	return &ValidatedCommand{
		Command:     command,
		IsValid:     true,
		Description: extractDescription(llmResponse, command),
	}, nil
}

func extractDescription(response, command string) string {
	// Try to extract explanation text before or after the command
	lines := strings.Split(response, "\n")
	var description strings.Builder

	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		// Skip the command line itself
		if strings.HasPrefix(trimmed, "ffmpeg") {
			continue
		}
		// Take a few lines around the command as description
		if i < len(lines)-1 && len(trimmed) > 0 && !strings.HasPrefix(trimmed, "ffmpeg") {
			description.WriteString(trimmed)
			description.WriteString(" ")
		}
	}

	desc := strings.TrimSpace(description.String())
	if desc == "" {
		return "FFmpeg command ready to execute"
	}
	return desc
}
