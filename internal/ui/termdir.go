package ui

import (
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// dirAwareCmd runs an agent CLI under tea.Exec, first telling the terminal
// the agent's working directory (OSC 7 for the cwd, OSC 0 for the tab
// title) and pointing both back at triage's own directory once it exits.
// Without this the tab keeps showing wherever triage was launched from.
type dirAwareCmd struct {
	cmd    *exec.Cmd
	stdout io.Writer
}

var _ tea.ExecCommand = (*dirAwareCmd)(nil)

func (c *dirAwareCmd) SetStdin(r io.Reader)  { c.cmd.Stdin = r }
func (c *dirAwareCmd) SetStderr(w io.Writer) { c.cmd.Stderr = w }
func (c *dirAwareCmd) SetStdout(w io.Writer) {
	c.cmd.Stdout = w
	c.stdout = w
}

func (c *dirAwareCmd) Run() error {
	dir := c.cmd.Dir
	if dir == "" {
		dir, _ = os.Getwd()
	}
	announceDir(c.stdout, dir)
	err := c.cmd.Run()
	if own, werr := os.Getwd(); werr == nil {
		announceDir(c.stdout, own)
	}
	return err
}

// announceDir is a no-op unless w is a terminal, so redirected output never
// picks up stray escape sequences.
func announceDir(w io.Writer, dir string) {
	if dir == "" || !isTerminal(w) {
		return
	}
	host, _ := os.Hostname()
	io.WriteString(w, dirEscapes(dir, host, homeDir()))
}

func dirEscapes(dir, host, home string) string {
	u := url.URL{Scheme: "file", Host: host, Path: dir}
	return "\x1b]7;" + u.String() + "\x07" + "\x1b]0;" + tildePath(dir, home) + "\x07"
}

// tildePath abbreviates home to "~", matching how bash's \w shows a path.
func tildePath(dir, home string) string {
	if home == "" {
		return dir
	}
	if dir == home {
		return "~"
	}
	if strings.HasPrefix(dir, home+string(filepath.Separator)) {
		return "~" + dir[len(home):]
	}
	return dir
}

func isTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	fi, err := f.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}

func homeDir() string {
	h, _ := os.UserHomeDir()
	return h
}

// LastDir is the working directory of the most recently resumed or started
// session, or "" if none was launched during this run.
func (m Model) LastDir() string { return m.lastDir }
