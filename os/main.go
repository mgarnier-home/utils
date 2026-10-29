package os

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"

	"github.com/charmbracelet/lipgloss"
	"github.com/fatih/color"
	"github.com/mgarnier-home/utils/logger"
)

var Logger = logger.NewLogger("[OS]", "%-10s ", lipgloss.NewStyle().Foreground(lipgloss.Color("#FFFFFF")), nil)

type OsCommand struct {
	OsCommand     string
	OsCommandArgs []string
	Dir           string
	Env           []string
}

func ExecOsCommandOutput(osCommand *OsCommand) (string, error) {
	Logger.Debugf("Executing OS command: \"%s %s\" in directory: \"%s\"", osCommand.OsCommand, strings.Join(osCommand.OsCommandArgs, " "), osCommand.Dir)

	cmd := exec.Command(osCommand.OsCommand, osCommand.OsCommandArgs...)
	cmd.Dir = osCommand.Dir
	if len(osCommand.Env) > 0 {
		cmd.Env = append(os.Environ(), osCommand.Env...)
	}

	output, err := cmd.CombinedOutput()

	if err != nil {
		out := strings.TrimSpace(string(output))

		return "", fmt.Errorf("error executing command \"%s %s\": %w\noutput: %s", osCommand.OsCommand, strings.Join(osCommand.OsCommandArgs, " "), err, out)
	}

	return string(output), nil
}

func ExecOsCommand(osCommand *OsCommand, commandLog string) error {
	Logger.Debugf("Executing OS command: \"%s %s\" in directory: \"%s\"", osCommand.OsCommand, strings.Join(osCommand.OsCommandArgs, " "), osCommand.Dir)

	cmd := exec.Command(osCommand.OsCommand, osCommand.OsCommandArgs...)
	cmd.Dir = osCommand.Dir
	if len(osCommand.Env) > 0 {
		cmd.Env = append(os.Environ(), osCommand.Env...)
	}

	stdout, _ := cmd.StdoutPipe()
	stderr, _ := cmd.StderrPipe()

	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); printExecCommandInfo(commandLog, stdout) }()
	go func() { defer wg.Done(); printExecCommandInfo(commandLog, stderr) }()

	if err := cmd.Start(); err != nil {
		return err
	}

	// Wait ferme les tubes : il faut d'abord les lire jusqu'au bout, sinon la fin de la sortie est perdue.
	wg.Wait()

	return cmd.Wait()
}

func printExecCommandInfo(command string, std io.ReadCloser) {
	scanner := bufio.NewScanner(std)
	scanner.Split(bufio.ScanLines)
	for scanner.Scan() {
		text := scanner.Text()

		if command == "" {
			color.Yellow(text)
		} else {
			color.Yellow(fmt.Sprintf("%s %s", command, text))
		}
	}
}

var mu sync.Mutex

func streamWithPrefix(reader io.Reader, writer io.Writer, prefix string, wg *sync.WaitGroup) {
	defer wg.Done()

	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		line := scanner.Text()
		mu.Lock()
		str := color.YellowString("%s - %s", prefix, line)
		Logger.Infof("%s", str)
		if writer != nil {
			fmt.Fprintf(writer, "%s\n", str)
			if f, ok := writer.(interface{ Flush() }); ok {
				f.Flush()
			}
		}
		mu.Unlock()
	}
}

func ExecOsCommandStream(osCommand *OsCommand, writer io.Writer, prefix string) error {
	Logger.Debugf("Executing command in directory: %s", osCommand.Dir)
	Logger.Debugf("%s %s", osCommand.OsCommand, strings.Join(osCommand.OsCommandArgs, " "))

	cmd := exec.Command(osCommand.OsCommand, osCommand.OsCommandArgs...)
	cmd.Dir = osCommand.Dir
	if len(osCommand.Env) > 0 {
		cmd.Env = append(os.Environ(), osCommand.Env...)
	}

	stdout, _ := cmd.StdoutPipe()
	stderr, _ := cmd.StderrPipe()

	var wg sync.WaitGroup
	wg.Add(2)
	go streamWithPrefix(stdout, writer, prefix, &wg)
	go streamWithPrefix(stderr, writer, prefix, &wg)

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("error starting command \"%s %s\": %w", osCommand.OsCommand, strings.Join(osCommand.OsCommandArgs, " "), err)
	}

	// Wait ferme les tubes : il faut d'abord les lire jusqu'au bout, sinon la fin de la sortie est perdue.
	wg.Wait()

	if err := cmd.Wait(); err != nil {
		return fmt.Errorf("error waiting for command \"%s %s\" to finish: %w", osCommand.OsCommand, strings.Join(osCommand.OsCommandArgs, " "), err)
	}

	return nil
}

func FileExists(filename string) (bool, error) {
	info, err := os.Stat(filename)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return !info.IsDir(), nil
}
