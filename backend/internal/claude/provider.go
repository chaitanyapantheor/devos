package claude

import (
	"bufio"
	"context"
	"fmt"
	"os/exec"
	"strings"
)

// AIProvider is the interface all AI backends implement.
type AIProvider interface {
	// Generate returns the full response for the given prompt.
	Generate(ctx context.Context, prompt string) (string, error)
	// GenerateStream returns a channel of text chunks as they arrive.
	GenerateStream(ctx context.Context, prompt string) (<-chan string, error)
}

// CLIProvider calls the claude CLI as a subprocess.
type CLIProvider struct {
	binary string // defaults to "claude"
}

func NewCLIProvider(binary string) *CLIProvider {
	if binary == "" {
		binary = "claude"
	}
	return &CLIProvider{binary: binary}
}

func (p *CLIProvider) Generate(ctx context.Context, prompt string) (string, error) {
	cmd := exec.CommandContext(ctx, p.binary, "-p", prompt)
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("claude CLI: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

func (p *CLIProvider) GenerateStream(ctx context.Context, prompt string) (<-chan string, error) {
	cmd := exec.CommandContext(ctx, p.binary, "-p", prompt)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("claude CLI pipe: %w", err)
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("claude CLI start: %w", err)
	}
	ch := make(chan string)
	go func() {
		defer close(ch)
		scanner := bufio.NewScanner(stdout)
		scanner.Split(bufio.ScanBytes)
		for scanner.Scan() {
			select {
			case <-ctx.Done():
				return
			case ch <- scanner.Text():
			}
		}
		cmd.Wait()
	}()
	return ch, nil
}
