// Command triage ("triAGe" — the AG is for "agent") is a terminal GUI for
// browsing, resuming, and cleaning up local session history left behind by
// AI coding agents (Claude Code, Antigravity, Gemini CLI, Codex, ...).
package main

import (
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/kbaljak/triAGe/internal/ui"
)

func main() {
	cwdFile := flag.String("cwd-file", "", "on exit, write the working directory of the last resumed or started session to this file")
	flag.Parse()

	p := tea.NewProgram(ui.New(), tea.WithAltScreen())
	final, err := p.Run()
	if err != nil {
		fmt.Fprintln(os.Stderr, "triage: "+err.Error())
		os.Exit(1)
	}

	if *cwdFile != "" {
		dir := ""
		if m, ok := final.(ui.Model); ok {
			dir = m.LastDir()
		}
		// Always write, even empty, so a reused file never yields a stale directory.
		if err := os.WriteFile(*cwdFile, []byte(dir), 0o600); err != nil {
			fmt.Fprintln(os.Stderr, "triage: "+err.Error())
			os.Exit(1)
		}
	}
}
