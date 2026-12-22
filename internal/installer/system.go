package installer

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// multilibEnabled reports whether /etc/pacman.conf has an active [multilib]
// section.
func multilibEnabled(content string) bool {
	for _, line := range strings.Split(content, "\n") {
		if strings.TrimSpace(line) == "[multilib]" {
			return true
		}
	}
	return false
}

// enableMultilibInConfig uncomments the [multilib] section (its header and
// the following Include line). It returns changed=false when there is nothing
// to uncomment.
func enableMultilibInConfig(content string) (string, bool) {
	lines := strings.Split(content, "\n")
	changed := false
	for i := 0; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) != "#[multilib]" {
			continue
		}
		lines[i] = "[multilib]"
		changed = true
		for j := i + 1; j < len(lines); j++ {
			trimmed := strings.TrimSpace(lines[j])
			if trimmed == "" || strings.HasPrefix(trimmed, "#") {
				if strings.HasPrefix(trimmed, "#Include") {
					lines[j] = strings.TrimPrefix(lines[j], "#")
					break
				}
				continue
			}
			break
		}
		break
	}
	return strings.Join(lines, "\n"), changed
}

func runEnableMultilib(ctx context.Context, r *Runner) error {
	const confPath = "/etc/pacman.conf"
	data, err := os.ReadFile(confPath)
	if err != nil {
		return fmt.Errorf("чтение %s: %w", confPath, err)
	}
	if multilibEnabled(string(data)) {
		r.logf("multilib уже включён")
		return nil
	}
	updated, changed := enableMultilibInConfig(string(data))
	if !changed {
		return fmt.Errorf("в %s не найден закомментированный блок [multilib]", confPath)
	}
	if r.DryRun {
		r.logf("[dry-run] включить [multilib] в %s и обновить базы пакетов", confPath)
		return r.RunSudo(ctx, "pacman", "-Sy", "--noconfirm")
	}
	tmp, err := os.CreateTemp("", "my_app_installer-pacman-*.conf")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.WriteString(updated); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := r.RunSudo(ctx, "install", "-m", "0644", tmpName, confPath); err != nil {
		return err
	}
	r.logf("multilib включён — обновляю базы пакетов")
	return r.RunSudo(ctx, "pacman", "-Sy", "--noconfirm")
}

// runBackup saves the existing configuration files and dconf dumps before the
// installer overwrites anything, so the user can always roll back by hand.
// Only the parts touched by the selection are backed up.
func runBackup(ctx context.Context, r *Runner, home, backupDir string, sel Selection) error {
	if r.DryRun {
		r.logf("[dry-run] резервная копия текущих конфигов в %s", backupDir)
		return nil
	}
	if err := os.MkdirAll(backupDir, 0o755); err != nil {
		return err
	}
	// Files are stored under backupDir with their path relative to $HOME,
	// e.g. backupDir/.config/albert/config.
	backupFile := func(rel string) error {
		src := filepath.Join(home, filepath.FromSlash(rel))
		fi, err := os.Stat(src)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		if fi.IsDir() {
			return nil
		}
		data, err := os.ReadFile(src)
		if err != nil {
			return err
		}
		dst := filepath.Join(backupDir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		return os.WriteFile(dst, data, fi.Mode().Perm())
	}
	backupDirTree := func(rel string) error {
		srcRoot := filepath.Join(home, filepath.FromSlash(rel))
		if _, err := os.Stat(srcRoot); errors.Is(err, os.ErrNotExist) {
			return nil
		} else if err != nil {
			return err
		}
		return filepath.WalkDir(srcRoot, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			sub, err := filepath.Rel(srcRoot, path)
			if err != nil {
				return err
			}
			return backupFile(filepath.Join(rel, sub))
		})
	}
	cinnamon := sel.HasEnv("cinnamon")
	if sel.AlbertConfig && sel.HasApp("albert") {
		if err := backupFile(".config/albert/config"); err != nil {
			return err
		}
	}
	if sel.Autostart {
		for _, id := range []string{"albert", "plank"} {
			if !sel.HasApp(id) {
				continue
			}
			if err := backupFile(".config/autostart/" + id + ".desktop"); err != nil {
				return err
			}
		}
	}
	if sel.PlankConfig && sel.HasApp("plank") {
		if err := backupDirTree(".config/plank"); err != nil {
			return err
		}
	}
	if cinnamon {
		if err := backupDirTree(".config/cinnamon/spices"); err != nil {
			return err
		}
	}
	dumpDconf := func(path, name string) error {
		out, err := r.Output(ctx, "dconf", "dump", path)
		if err != nil {
			return fmt.Errorf("dconf dump %s: %w", path, err)
		}
		dst := filepath.Join(backupDir, name)
		if err := os.WriteFile(dst, []byte(out), 0o644); err != nil {
			return err
		}
		r.logf("dconf %s → %s", path, dst)
		return nil
	}
	if cinnamon {
		if err := dumpDconf("/org/cinnamon/", "cinnamon.dconf"); err != nil {
			return err
		}
	}
	if sel.PlankConfig && sel.HasApp("plank") {
		if err := dumpDconf("/net/launchpad/plank/", "plank.dconf"); err != nil {
			return err
		}
	}
	r.logf("Резервная копия: %s", backupDir)
	return nil
}
