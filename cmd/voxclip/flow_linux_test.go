//go:build integration

package main

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestDefaultFlowCancellation(t *testing.T) {
	if stage := os.Getenv("VOXCLIP_TEST_CHILD"); stage != "" {
		os.Args = []string{"voxclip", "--pid-file", "run.pid", "--model", "./model.bin", "--auto-download=false", "--silence-gate=false", "--no-progress"}
		if stage == "existing" || stage == "symlink" {
			os.Args = []string{"voxclip", "record", "--output", "saved.wav", "--pid-file", "run.pid", "--no-progress"}
		}
		main()
		os.Exit(0)
	}

	signal := func(sig string) string {
		return "\n/bin/sleep 6 &\nkill -" + sig + " $PPID\nwait"
	}
	for _, tc := range []struct {
		name                       string
		record, whisper, clipboard string
		closedPipe, normalStop     bool
		wantWarning                string
		wantStdout                 string
	}{
		{name: "pw-record", record: signal("INT")},
		{name: "whisper", whisper: signal("TERM")},
		{name: "wl-copy", clipboard: signal("TERM"), wantStdout: "private\n"},
		{name: "closed pipe", closedPipe: true},
		{name: "normal stop", record: "\ntrap 'exit 0' INT" + signal("USR1"), normalStop: true, wantStdout: "private\n"},
		{name: "existing", record: signal("TERM")},
		{name: "symlink", record: signal("TERM")},
		{name: "hangup", record: signal("HUP")},
		{name: "suspend", record: signal("TSTP")},
		{name: "refusal", clipboard: "\nexit 5", wantWarning: "failed to copy", wantStdout: "private\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			require.NoError(t, os.WriteFile(filepath.Join(dir, "model.bin"), []byte("model"), 0o600))
			var saved string
			record := `for path do :; done; echo audio > "$path"`
			if tc.name == "existing" || tc.name == "symlink" {
				saved = filepath.Join(dir, "saved.wav")
				if tc.name == "symlink" {
					require.NoError(t, os.Symlink("original", saved))
				}
				require.NoError(t, os.WriteFile(saved, []byte("original"), 0o600))
				record = ""
			}
			for name, action := range map[string]string{
				"pw-record": record + tc.record,
				"whisper":   `while [ "$1" != -of ]; do shift; done; echo private > "$2.txt"` + tc.whisper,
				"wl-copy":   `read -r text || :` + tc.clipboard,
			} {
				require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\nset -eu\n"+action+"\n"), 0o700))
			}
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestDefaultFlowCancellation$")
			cmd.Dir = dir
			cmd.Env = []string{"VOXCLIP_TEST_CHILD=" + tc.name, "HOME=" + dir, "TMPDIR=" + dir, "PATH=" + dir, "VOXCLIP_WHISPER_PATH=" + filepath.Join(dir, "whisper")}
			cmd.WaitDelay = time.Second
			var stdout, stderr bytes.Buffer
			cmd.Stdout = &stdout
			cmd.Stderr = &stderr
			if tc.closedPipe {
				r, w, err := os.Pipe()
				require.NoError(t, err)
				require.NoError(t, r.Close())
				defer w.Close()
				cmd.Stdout = w
			}
			err := cmd.Run()
			require.NoFileExists(t, filepath.Join(dir, "run.pid"))
			if saved != "" {
				data, readErr := os.ReadFile(saved)
				require.NoError(t, readErr)
				require.Equal(t, "original", string(data))
				require.NoError(t, os.Remove(saved))
			}
			require.NoError(t, filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
				require.NotContains(t, []string{".txt", ".wav"}, filepath.Ext(path), path)
				return err
			}))
			require.Equal(t, tc.wantStdout, stdout.String())
			if tc.normalStop {
				require.NoError(t, err, "a recorder helper kept stderr open after SIGUSR1")
				return
			}
			require.NotContains(t, stderr.String(), "transcript copied")
			if tc.wantWarning != "" {
				require.NoError(t, err)
				require.Contains(t, stderr.String(), tc.wantWarning)
				return
			}
			require.Error(t, err)
			if !tc.closedPipe {
				require.Equal(t, 1, cmd.ProcessState.ExitCode(), stderr.String())
				require.Contains(t, stderr.String(), "context canceled")
			}
		})
	}
}
