package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"
)

const maxScriptBytes = 1 << 20 // 1 MB per script

// Commands that would wreck the server. A script containing one is refused.
var dangerous = []*regexp.Regexp{
	regexp.MustCompile(`rm\s+-[a-zA-Z]*r[a-zA-Z]*f?\s+(--no-preserve-root\s+)?/(\s|$|\*)`),
	regexp.MustCompile(`rm\s+-[a-zA-Z]*f[a-zA-Z]*r[a-zA-Z]*\s+/(\s|$|\*)`),
	regexp.MustCompile(`\bmkfs(\.[a-z0-9]+)?\s+/dev/`),
	regexp.MustCompile(`\bdd\s+[^\n]*of=/dev/(sd|nvme|vd|xvd|hd)`),
	regexp.MustCompile(`:\(\)\s*\{\s*:\|:&\s*\};:`),
	regexp.MustCompile(`>\s*/dev/(sd|nvme|vd|xvd|hd)[a-z0-9]*\b`),
	regexp.MustCompile(`chmod\s+-R\s+0?777\s+/(\s|$)`),
}

// prepareScript normalises and checks a script before it runs.
func prepareScript(raw []byte) ([]byte, error) {
	if len(raw) == 0 {
		return nil, errors.New("script is empty")
	}
	if len(raw) > maxScriptBytes {
		return nil, fmt.Errorf("script is larger than %d KB", maxScriptBytes/1024)
	}
	raw = bytes.TrimPrefix(raw, []byte("\xef\xbb\xbf"))       // UTF-8 BOM
	raw = bytes.ReplaceAll(raw, []byte("\r\n"), []byte("\n")) // CRLF -> LF
	if !bytes.HasPrefix(raw, []byte("#!")) {
		return nil, errors.New("script has no shebang line (#!/bin/bash)")
	}
	for _, re := range dangerous {
		if loc := re.Find(raw); loc != nil {
			return nil, fmt.Errorf("script contains a blocked command: %q", strings.TrimSpace(string(loc)))
		}
	}
	return raw, nil
}

// runScript fetches a script from the source and runs it with the terminal attached.
func (a *App) runScript(path string, args ...string) error {
	info("Loading %s", paint(cBold, path))
	raw, err := a.src.Read(path)
	if err != nil {
		return fmt.Errorf("could not load %s: %w", path, err)
	}
	body, err := prepareScript(raw)
	if err != nil {
		a.log.Printf("REFUSED %s: %v", path, err)
		return err
	}
	tmp, err := os.CreateTemp("", "adionodes-*.sh")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(body); err != nil {
		tmp.Close()
		return err
	}
	tmp.Close()
	_ = os.Chmod(tmp.Name(), 0o700)

	fmt.Println(paint(cGray, line(60)))
	start := time.Now()
	cmd := exec.Command("bash", append([]string{tmp.Name()}, args...)...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	cmd.Env = append(os.Environ(), "ADIONODES=1", "ADIONODES_REPO_FILE="+path)
	a.log.Printf("RUN %s %v", path, args)
	err = a.runForeground(cmd)
	fmt.Println(paint(cGray, line(60)))
	took := time.Since(start).Round(time.Second)
	if err != nil {
		a.log.Printf("FAIL %s after %s: %v", path, took, err)
		return fmt.Errorf("%s finished with an error (%v) after %s", filepath.Base(path), err, took)
	}
	a.log.Printf("OK %s in %s", path, took)
	ok("%s finished in %s", filepath.Base(path), took)
	return nil
}

// runShell runs a one-line diagnostic command from system-commands.json.
func (a *App) runShell(command string) error {
	fmt.Println(paint(cGray, "$ "+command))
	cmd := exec.Command("bash", "-c", command)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	a.log.Printf("SYSTEM %s", command)
	return a.runForeground(cmd)
}

// runForeground lets Ctrl+C stop the child (for example "logs -f") without closing the console.
func (a *App) runForeground(cmd *exec.Cmd) error {
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sig)
	if err := cmd.Start(); err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	for {
		select {
		case err := <-done:
			var ee *exec.ExitError
			if errors.As(err, &ee) && ee.ProcessState != nil {
				ws, okw := ee.Sys().(syscall.WaitStatus)
				if ee.ExitCode() == 130 || (okw && ws.Signaled() && ws.Signal() == os.Interrupt) {
					fmt.Println()
					info("Stopped with Ctrl+C")
					return nil
				}
			}
			return err
		case s := <-sig:
			if cmd.Process != nil {
				_ = cmd.Process.Signal(s) // the terminal already sent it to the child too; this covers non-tty runs
			}
		}
	}
}
