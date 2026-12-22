package installer

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

// Runner executes the side effects of a plan. In DryRun mode nothing is
// executed or written: every action is only logged.
type Runner struct {
	DryRun bool
	Out    func(string)
}

func (r *Runner) logf(format string, args ...any) {
	if r.Out != nil {
		r.Out(fmt.Sprintf(format, args...))
	}
}

// Run executes a command as the current user.
func (r *Runner) Run(ctx context.Context, name string, args ...string) error {
	return r.exec(ctx, "", "", name, args...)
}

// RunDir executes a command in the given working directory.
func (r *Runner) RunDir(ctx context.Context, dir, name string, args ...string) error {
	return r.exec(ctx, dir, "", name, args...)
}

// RunSudo executes a command through sudo. Sudo credentials must have been
// validated beforehand (see the TUI's sudo -v step).
func (r *Runner) RunSudo(ctx context.Context, name string, args ...string) error {
	return r.exec(ctx, "", "", "sudo", append([]string{name}, args...)...)
}

// RunInput executes a command feeding stdin to it.
func (r *Runner) RunInput(ctx context.Context, stdin, name string, args ...string) error {
	return r.exec(ctx, "", stdin, name, args...)
}

func (r *Runner) exec(ctx context.Context, dir, stdin, name string, args ...string) error {
	if r.DryRun {
		var b strings.Builder
		b.WriteString("[dry-run] ")
		if dir != "" {
			fmt.Fprintf(&b, "(cd %s) ", dir)
		}
		b.WriteString(name)
		for _, a := range args {
			b.WriteString(" ")
			b.WriteString(a)
		}
		if stdin != "" {
			fmt.Fprintf(&b, "  # stdin: %d строк", strings.Count(stdin, "\n"))
		}
		r.logf("%s", b.String())
		return nil
	}

	r.logf("$ %s %s", name, strings.Join(args, " "))
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	out := &lineWriter{emit: r.Out}
	errOut := &lineWriter{emit: r.Out}
	cmd.Stdout = out
	cmd.Stderr = errOut
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}
	err := cmd.Run()
	out.Flush()
	errOut.Flush()
	if err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("отменено")
		}
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

// Output runs a command and returns its combined stdout.
func (r *Runner) Output(ctx context.Context, name string, args ...string) (string, error) {
	if r.DryRun {
		r.logf("[dry-run] %s %s", name, strings.Join(args, " "))
		return "", nil
	}
	var buf bytes.Buffer
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	if err := cmd.Run(); err != nil {
		return buf.String(), fmt.Errorf("%s: %w", name, err)
	}
	return buf.String(), nil
}

// WriteFile atomically writes a file, creating parent directories.
// Existing symlinks are written through rather than replaced.
func (r *Runner) WriteFile(path string, data []byte, perm os.FileMode) error {
	if r.DryRun {
		r.logf("[dry-run] записать %s (%d байт)", path, len(data))
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if fi, err := os.Lstat(path); err == nil && fi.Mode()&os.ModeSymlink != 0 {
		return os.WriteFile(path, data, perm)
	}
	tmp := path + ".tmp-installer"
	if err := os.WriteFile(tmp, data, perm); err != nil {
		return err
	}
	if err := os.Chmod(tmp, perm); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

// startSudoKeepalive refreshes the sudo timestamp while long package
// operations run, so yay/pacman never stop mid-install to ask for a password.
func startSudoKeepalive(ctx context.Context) func() {
	cctx, cancel := context.WithCancel(ctx)
	go func() {
		t := time.NewTicker(45 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-cctx.Done():
				return
			case <-t.C:
				_ = exec.CommandContext(cctx, "sudo", "-n", "-v").Run()
			}
		}
	}()
	return cancel
}

var ansiRE = regexp.MustCompile(`\x1b\[[0-9;?]*[ -/]*[@-~]`)

// lineWriter splits a command's output stream into clean lines for the TUI.
type lineWriter struct {
	mu   sync.Mutex
	buf  []byte
	emit func(string)
}

func (w *lineWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.buf = append(w.buf, p...)
	for {
		i := bytes.IndexByte(w.buf, '\n')
		if i < 0 {
			break
		}
		w.flushLine(string(w.buf[:i]))
		w.buf = w.buf[i+1:]
	}
	return len(p), nil
}

func (w *lineWriter) Flush() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if len(w.buf) > 0 {
		w.flushLine(string(w.buf))
		w.buf = nil
	}
}

func (w *lineWriter) flushLine(line string) {
	line = strings.TrimSuffix(line, "\r")
	if i := strings.LastIndexByte(line, '\r'); i >= 0 {
		line = line[i+1:]
	}
	line = ansiRE.ReplaceAllString(line, "")
	line = strings.TrimRight(line, " \t")
	if strings.TrimSpace(line) == "" {
		return
	}
	if w.emit != nil {
		w.emit(line)
	}
}
