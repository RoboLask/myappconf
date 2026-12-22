// Package installer plans and executes the installation: yay bootstrap,
// pacman/AUR package installation and applying the Cinnamon, Albert, Plank
// and autostart configuration snapshots.
package installer

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"my_app_installer/internal/catalog"
)

// EventType identifies what happened during plan execution.
type EventType int

const (
	EventLog EventType = iota
	EventStepStart
	EventStepDone
	EventDone
)

// Event is sent to the TUI while the plan is executed.
type Event struct {
	Type      EventType
	StepIndex int
	Title     string
	Line      string
	Err       error
	BackupDir string
}

// Selection is the result of the three TUI selection screens.
type Selection struct {
	Environments []string
	Apps         map[string]bool
	PlankConfig  bool
	AlbertConfig bool
	Autostart    bool
	SuperKeys    bool
	DryRun       bool
}

// HasEnv reports whether the environment was selected.
func (s Selection) HasEnv(id string) bool {
	for _, e := range s.Environments {
		if e == id {
			return true
		}
	}
	return false
}

// HasApp reports whether the application was selected.
func (s Selection) HasApp(id string) bool { return s.Apps[id] }

// Step is one named unit of work shown in the progress screen.
type Step struct {
	Title string
	Run   func(ctx context.Context, r *Runner) error
}

// Plan is everything BuildPlan decided to do for a Selection.
type Plan struct {
	Selection    Selection
	RepoPackages []string
	AURPackages  []string
	Steps        []Step
	Actions      []string // human-readable config changes for the confirm screen
	BackupDir    string
}

// CheckHost verifies that the installer runs on an Arch-based system.
func CheckHost() error {
	if runtime.GOOS != "linux" {
		return errors.New("поддерживается только Linux")
	}
	if _, err := exec.LookPath("pacman"); err != nil {
		return errors.New("не найден pacman: программа рассчитана на Arch Linux / EndeavourOS")
	}
	if data, err := os.ReadFile("/etc/os-release"); err == nil {
		id, idLike := "", ""
		for _, line := range strings.Split(string(data), "\n") {
			switch {
			case strings.HasPrefix(line, "ID="):
				id = strings.Trim(strings.TrimPrefix(line, "ID="), `"`)
			case strings.HasPrefix(line, "ID_LIKE="):
				idLike = strings.Trim(strings.TrimPrefix(line, "ID_LIKE="), `"`)
			}
		}
		isArch := id == "arch"
		for _, f := range strings.Fields(idLike) {
			if f == "arch" {
				isArch = true
			}
		}
		if !isArch {
			return fmt.Errorf("поддерживаются только Arch-совместимые системы (ID=%q, ID_LIKE=%q)", id, idLike)
		}
	}
	return nil
}

// CheckUser refuses to run as root: yay/makepkg cannot build packages as root.
func CheckUser() error {
	if os.Geteuid() == 0 {
		return errors.New("не запускайте установщик от root: запустите его от обычного пользователя, sudo спросим при необходимости")
	}
	return nil
}

func packagesFor(sel Selection) (repo, aur []string) {
	seen := map[string]bool{}
	addRepo := func(p string) {
		if !seen[p] {
			seen[p] = true
			repo = append(repo, p)
		}
	}
	if sel.HasEnv("cinnamon") {
		for _, p := range catalog.CinnamonPackages {
			addRepo(p)
		}
	}
	for _, app := range catalog.Apps {
		if !sel.HasApp(app.ID) {
			continue
		}
		if app.Source == catalog.AUR {
			aur = append(aur, app.Package)
		} else {
			addRepo(app.Package)
		}
	}
	return repo, aur
}

// BuildPlan turns a selection into an ordered list of steps. It reads the
// embedded configuration snapshot, but never touches the system. Selecting no
// desktop environment is allowed: then only packages (and any Albert/Plank
// configuration that does not depend on Cinnamon) are installed.
func BuildPlan(sel Selection) (*Plan, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("не удалось определить домашний каталог: %w", err)
	}
	plan := &Plan{Selection: sel}
	plan.RepoPackages, plan.AURPackages = packagesFor(sel)
	if len(plan.RepoPackages) == 0 && len(plan.AURPackages) == 0 {
		return nil, errors.New("нечего устанавливать: не выбрано ни окружения, ни приложений")
	}
	selected := func(id string) bool { return sel.HasApp(id) }
	cinnamon := sel.HasEnv("cinnamon")

	// yay is only needed when there are AUR packages to install.
	if len(plan.AURPackages) > 0 {
		plan.Steps = append(plan.Steps, Step{Title: "AUR-помощник yay", Run: runEnsureYay})
	}
	// Steam lives in [multilib]; enable the repository on a clean Arch install.
	if selected("steam") {
		plan.Steps = append(plan.Steps, Step{Title: "Multilib для Steam", Run: runEnableMultilib})
	}
	if len(plan.RepoPackages) > 0 {
		repoPkgs := append([]string(nil), plan.RepoPackages...)
		plan.Steps = append(plan.Steps, Step{
			Title: "Пакеты репозиториев (" + strconv.Itoa(len(repoPkgs)) + ")",
			Run: func(ctx context.Context, r *Runner) error {
				return r.RunSudo(ctx, "pacman", append([]string{"-S", "--needed", "--noconfirm"}, repoPkgs...)...)
			},
		})
	}
	if len(plan.AURPackages) > 0 {
		aurPkgs := append([]string(nil), plan.AURPackages...)
		plan.Steps = append(plan.Steps, Step{
			Title: "Пакеты AUR (" + strconv.Itoa(len(aurPkgs)) + ")",
			Run: func(ctx context.Context, r *Runner) error {
				return r.Run(ctx, "yay", append([]string{"-S", "--needed", "--noconfirm"}, aurPkgs...)...)
			},
		})
	}

	// Configuration changes are collected first, so the backup step is added
	// only when there is something to back up for.
	var configSteps []Step
	var actions []string

	if cinnamon {
		// Cinnamon panel + theme + applets have no toggle: they always follow
		// the Cinnamon choice.
		panelDconf, err := readAsset("cinnamon/panel.dconf")
		if err != nil {
			return nil, err
		}
		configSteps = append(configSteps, Step{
			Title: "Панель и тема Cinnamon",
			Run: func(ctx context.Context, r *Runner) error {
				return runCinnamonPanel(ctx, r, home, panelDconf, selected)
			},
		})
		actions = append(actions, "Панель и тема Cinnamon (авто)")

		// Alt+Space must be free for Albert, so clear Cinnamon's window-menu key.
		if selected("albert") {
			configSteps = append(configSteps, Step{Title: "Хоткей Albert: Alt+Space", Run: runFreeAltSpace})
			actions = append(actions, "Освободить Alt+Space под Albert (авто)")
		}

		if sel.SuperKeys {
			keysDconf, err := readAsset("cinnamon/keybindings-super.dconf")
			if err != nil {
				return nil, err
			}
			configSteps = append(configSteps, Step{
				Title: "Хоткеи Super+",
				Run: func(ctx context.Context, r *Runner) error {
					return r.RunInput(ctx, string(keysDconf), "dconf", "load", "/org/cinnamon/desktop/keybindings/")
				},
			})
			actions = append(actions, "Хоткеи Super+: W → firefox, Q → velocitty, C → закрыть окно")
		}
	}

	if sel.AlbertConfig && selected("albert") {
		cfg, err := readAsset("albert/config")
		if err != nil {
			return nil, err
		}
		dst := filepath.Join(home, ".config", "albert", "config")
		configSteps = append(configSteps, Step{
			Title: "Конфиг Albert",
			Run: func(ctx context.Context, r *Runner) error {
				return r.WriteFile(dst, cfg, 0o644)
			},
		})
		actions = append(actions, "Конфиг Albert (hotkey=Alt+Space)")
	}

	if sel.PlankConfig && selected("plank") {
		var chosen []dockItem
		var names []string
		for _, app := range catalog.Apps {
			if !selected(app.ID) || app.DockItem == "" {
				continue
			}
			data, err := readAsset("plank/launchers/" + app.DockItem)
			if err != nil {
				return nil, err
			}
			chosen = append(chosen, dockItem{File: app.DockItem, Data: data})
			names = append(names, app.Name)
		}
		dconf := plankDconf(dockItemFiles(chosen))
		configSteps = append(configSteps, Step{
			Title: "Конфиг Plank",
			Run: func(ctx context.Context, r *Runner) error {
				for _, it := range chosen {
					dst := filepath.Join(home, ".config", "plank", "dock1", "launchers", it.File)
					if err := r.WriteFile(dst, it.Data, 0o644); err != nil {
						return err
					}
				}
				return r.RunInput(ctx, dconf, "dconf", "load", "/net/launchpad/plank/docks/dock1/")
			},
		})
		if len(names) > 0 {
			actions = append(actions, "Конфиг Plank: док ("+strings.Join(names, ", ")+")")
		} else {
			actions = append(actions, "Конфиг Plank: тема дока Transparent (лаунчеры не выбраны)")
		}
	}

	if sel.Autostart {
		type autoFile struct {
			ID   string
			Data []byte
		}
		var autos []autoFile
		var names []string
		for _, id := range []string{"albert", "plank"} {
			if !selected(id) {
				continue
			}
			data, err := readAsset("autostart/" + id + ".desktop")
			if err != nil {
				return nil, err
			}
			autos = append(autos, autoFile{ID: id, Data: data})
			names = append(names, strings.ToUpper(id[:1])+id[1:])
		}
		if len(autos) > 0 {
			configSteps = append(configSteps, Step{
				Title: "Автозапуск",
				Run: func(ctx context.Context, r *Runner) error {
					for _, a := range autos {
						dst := filepath.Join(home, ".config", "autostart", a.ID+".desktop")
						if err := r.WriteFile(dst, a.Data, 0o644); err != nil {
							return err
						}
					}
					return nil
				},
			})
			actions = append(actions, "Автозапуск: "+strings.Join(names, ", "))
		}
	}

	// Backup goes before any configuration change.
	if len(configSteps) > 0 {
		backupDir := filepath.Join(home, ".local", "state", "my_app_installer", "backups", time.Now().Format("20060102-150405"))
		plan.BackupDir = backupDir
		plan.Steps = append(plan.Steps, Step{
			Title: "Резервная копия конфигов",
			Run: func(ctx context.Context, r *Runner) error {
				return runBackup(ctx, r, home, backupDir, sel)
			},
		})
		plan.Steps = append(plan.Steps, configSteps...)
	}
	plan.Actions = actions

	return plan, nil
}

// Execute runs the plan sequentially, sending progress events to events.
// It always finishes with an EventDone event; the caller closes the channel.
func Execute(ctx context.Context, plan *Plan, events chan<- Event) {
	emit := func(ev Event) { events <- ev }
	r := &Runner{
		DryRun: plan.Selection.DryRun,
		Out:    func(line string) { emit(Event{Type: EventLog, Line: line}) },
	}
	if !r.DryRun {
		stop := startSudoKeepalive(ctx)
		defer stop()
	}

	var firstErr error
	for i, st := range plan.Steps {
		if err := ctx.Err(); err != nil {
			firstErr = errors.New("отменено пользователем")
			break
		}
		emit(Event{Type: EventStepStart, StepIndex: i, Title: st.Title})
		if err := st.Run(ctx, r); err != nil {
			if ctx.Err() != nil {
				err = errors.New("отменено пользователем")
			}
			firstErr = fmt.Errorf("%s: %w", st.Title, err)
			emit(Event{Type: EventStepDone, StepIndex: i, Title: st.Title, Err: err})
			break
		}
		emit(Event{Type: EventStepDone, StepIndex: i, Title: st.Title})
	}
	if firstErr == nil && ctx.Err() != nil {
		firstErr = errors.New("отменено пользователем")
	}
	emit(Event{Type: EventDone, Err: firstErr, BackupDir: plan.BackupDir})
}
