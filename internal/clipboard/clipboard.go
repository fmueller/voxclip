package clipboard

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/fmueller/voxclip/internal/process"
)

var ErrUnavailable = errors.New("no clipboard command available")

type commandSpec struct {
	name string
	args []string
}

func CopyText(ctx context.Context, value string) error {
	if ctx == nil {
		ctx = context.Background()
	}

	cmdSpec, err := detectCommand()
	if err != nil {
		return err
	}

	copyCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()

	cmd := exec.CommandContext(copyCtx, cmdSpec.name, cmdSpec.args...)
	process.Isolate(cmd)
	cmd.WaitDelay = time.Second
	input := strings.NewReader(value)
	cmd.Stdin = input

	runErr := cmd.Run()
	// os/exec can suppress EPIPE when the command exits successfully.
	if runErr == nil && input.Len() != 0 {
		runErr = errors.New("clipboard command closed stdin before receiving the full transcript")
	}
	if runErr != nil {
		if cmd.Process != nil {
			_ = process.Kill(cmd)
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := copyCtx.Err(); errors.Is(err, context.DeadlineExceeded) {
			return fmt.Errorf("copy to clipboard timed out: %w", err)
		}
		return fmt.Errorf("copy to clipboard: %w", runErr)
	}

	return nil
}

func detectCommand() (commandSpec, error) {
	if runtime.GOOS == "darwin" {
		if _, err := exec.LookPath("pbcopy"); err == nil {
			return commandSpec{name: "pbcopy"}, nil
		}
		return commandSpec{}, ErrUnavailable
	}

	if _, err := exec.LookPath("wl-copy"); err == nil {
		return commandSpec{name: "wl-copy"}, nil
	}

	if _, err := exec.LookPath("xclip"); err == nil {
		return commandSpec{name: "xclip", args: []string{"-selection", "clipboard", "-in", "-silent"}}, nil
	}

	return commandSpec{}, ErrUnavailable
}
