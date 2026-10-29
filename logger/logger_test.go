package logger

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/log"
)

func captureLogOutput(t *testing.T) *bytes.Buffer {
	t.Helper()

	buffer := &bytes.Buffer{}
	log.SetOutput(buffer)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })

	return buffer
}

func TestInfoKeepsPercentSignLiteral(t *testing.T) {
	buffer := captureLogOutput(t)

	logger := &Logger{style: lipgloss.NewStyle()}
	logger.Info("50% done")

	if output := buffer.String(); !strings.Contains(output, "50% done") {
		t.Errorf("expected output to contain %q, got %q", "50% done", output)
	}
}

func TestInfofKeepsFormattedPercentSignThroughParent(t *testing.T) {
	buffer := captureLogOutput(t)

	parent := &Logger{style: lipgloss.NewStyle()}
	child := &Logger{name: "child", nameFormat: "%s ", style: lipgloss.NewStyle(), parent: parent}
	child.Infof("disk at %d%%", 79)

	if output := buffer.String(); !strings.Contains(output, "child disk at 79%") || strings.Contains(output, "%!") {
		t.Errorf("expected output to contain %q without format errors, got %q", "child disk at 79%", output)
	}
}
