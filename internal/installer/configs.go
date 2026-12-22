package installer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"my_app_installer/assets"
	"my_app_installer/internal/catalog"
)

func readAsset(name string) ([]byte, error) {
	b, err := assets.FS.ReadFile(name)
	if err != nil {
		return nil, fmt.Errorf("встроенный ресурс %s: %w", name, err)
	}
	return b, nil
}

// runCinnamonPanel applies the panel/theme dconf keys and copies the applet
// settings. Applet JSON files are read by Cinnamon on applet start, so a
// session restart is needed for them to take effect.
func runCinnamonPanel(ctx context.Context, r *Runner, home string, panelDconf []byte, selected func(string) bool) error {
	if err := r.RunInput(ctx, string(panelDconf), "dconf", "load", "/org/cinnamon/"); err != nil {
		return err
	}
	copied := 0
	err := fs.WalkDir(assets.FS, "cinnamon/spices", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel := strings.TrimPrefix(path, "cinnamon/spices/")
		data, err := assets.FS.ReadFile(path)
		if err != nil {
			return err
		}
		if strings.HasPrefix(rel, "grouped-window-list@cinnamon.org/") {
			data = patchPinnedApps(data, selected)
		}
		dst := filepath.Join(home, ".config", "cinnamon", "spices", filepath.FromSlash(rel))
		if err := r.WriteFile(dst, data, 0o644); err != nil {
			return err
		}
		copied++
		return nil
	})
	if err != nil {
		return fmt.Errorf("апплеты Cinnamon: %w", err)
	}
	r.logf("Панель, тема и %d файлов настроек апплетов Cinnamon", copied)
	return nil
}

// patchPinnedApps keeps only pinned panel launchers whose applications were
// actually selected (nemo is always installed with Cinnamon).
func patchPinnedApps(data []byte, selected func(string) bool) []byte {
	var root map[string]json.RawMessage
	if err := json.Unmarshal(data, &root); err != nil {
		return data
	}
	raw, ok := root["pinned-apps"]
	if !ok {
		return data
	}
	var pin map[string]any
	if err := json.Unmarshal(raw, &pin); err != nil {
		return data
	}
	pinned := []string{"nemo.desktop"}
	for _, app := range catalog.Apps {
		if app.Pin != "" && selected(app.ID) {
			pinned = append(pinned, app.Pin)
		}
	}
	pin["value"] = pinned
	updated, err := json.Marshal(pin)
	if err != nil {
		return data
	}
	root["pinned-apps"] = updated
	out, err := json.MarshalIndent(root, "", "    ")
	if err != nil {
		return data
	}
	return append(out, '\n')
}

// runFreeAltSpace clears Cinnamon's window-menu shortcut so Albert's
// Alt+Space hotkey is not intercepted by the desktop.
func runFreeAltSpace(ctx context.Context, r *Runner) error {
	if err := r.Run(ctx, "dconf", "write", "/org/cinnamon/desktop/keybindings/wm/activate-window-menu", "@as []"); err != nil {
		return err
	}
	r.logf("Хоткей Alt+Space освобождён (activate-window-menu очищен) — его занимает Albert")
	return nil
}

// runEnsureYay installs yay if it is missing: from the repo when available
// (EndeavourOS), otherwise by building yay-bin from the AUR with makepkg.
func runEnsureYay(ctx context.Context, r *Runner) error {
	if _, err := exec.LookPath("yay"); err == nil {
		r.logf("yay уже установлен")
		return nil
	}
	if err := exec.Command("pacman", "-Si", "yay").Run(); err == nil {
		r.logf("yay найден в репозитории — устанавливаю")
		return r.RunSudo(ctx, "pacman", "-S", "--needed", "--noconfirm", "yay")
	}
	r.logf("yay не найден — собираю yay-bin из AUR")
	if err := r.RunSudo(ctx, "pacman", "-S", "--needed", "--noconfirm", "git", "base-devel"); err != nil {
		return err
	}
	tmp := filepath.Join(os.TempDir(), "my_app_installer-yay-bin")
	if !r.DryRun {
		_ = os.RemoveAll(tmp)
	}
	if err := r.Run(ctx, "git", "clone", "--depth", "1", "https://aur.archlinux.org/yay-bin.git", tmp); err != nil {
		return err
	}
	if err := r.RunDir(ctx, tmp, "makepkg", "-si", "--noconfirm"); err != nil {
		return err
	}
	if r.DryRun {
		return nil
	}
	if _, err := exec.LookPath("yay"); err != nil {
		return errors.New("yay не найден после сборки")
	}
	return nil
}

type dockItem struct {
	File string
	Data []byte
}

// plankDconf renders the dock settings for the given launcher files.
func plankDconf(itemFiles []string) string {
	var b strings.Builder
	b.WriteString("[/]\n")
	if len(itemFiles) == 0 {
		b.WriteString("dock-items=@as []\n")
	} else {
		quoted := make([]string, len(itemFiles))
		for i, f := range itemFiles {
			quoted[i] = "'" + strings.ReplaceAll(f, "'", `\'`) + "'"
		}
		fmt.Fprintf(&b, "dock-items=[%s]\n", strings.Join(quoted, ", "))
	}
	b.WriteString("theme='Transparent'\n")
	return b.String()
}

func dockItemFiles(items []dockItem) []string {
	out := make([]string, len(items))
	for i, it := range items {
		out[i] = it.File
	}
	return out
}
