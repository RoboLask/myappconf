// Package catalog describes everything the installer can install:
// desktop environments, applications and the packages behind them.
package catalog

import (
	_ "embed"
	"fmt"
	"strings"
)

// Source is the repository an application comes from.
type Source string

const (
	Repo Source = "repo"
	AUR  Source = "AUR"
)

// App is a selectable application.
type App struct {
	ID       string
	Name     string
	Package  string
	Source   Source
	DockItem string // optional Plank launcher file under assets/plank/launchers/
	Pin      string // optional .desktop entry pinned on the Cinnamon panel
}

//go:embed apps.txt
var appsData []byte

// Apps is the application list shown in the TUI, in display order. It is
// loaded from apps.txt: edit that file to add, remove or reorder applications.
var Apps = mustLoadApps(appsData)

func mustLoadApps(data []byte) []App {
	apps, err := parseApps(data)
	if err != nil {
		panic("catalog: " + err.Error())
	}
	return apps
}

// parseApps parses apps.txt. Each non-comment line has pipe-separated fields:
//
//	id | Name | package | repo|AUR [| dockitem [| pin]]
func parseApps(data []byte) ([]App, error) {
	var apps []App
	ids := map[string]int{}
	pkgs := map[string]int{}
	docks := map[string]int{}
	pins := map[string]int{}
	for i, raw := range strings.Split(string(data), "\n") {
		lineNo := i + 1
		line := strings.TrimSpace(strings.TrimSuffix(raw, "\r"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.Split(line, "|")
		if len(parts) < 4 || len(parts) > 6 {
			return nil, fmt.Errorf("apps.txt:%d: нужно 4–6 полей, разделённых «|»: %q", lineNo, line)
		}
		for j := range parts {
			parts[j] = strings.TrimSpace(parts[j])
		}
		app := App{ID: parts[0], Name: parts[1], Package: parts[2]}
		if app.ID == "" || app.Name == "" || app.Package == "" {
			return nil, fmt.Errorf("apps.txt:%d: id, название и пакет обязательны: %q", lineNo, line)
		}
		for _, r := range app.ID {
			if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_') {
				return nil, fmt.Errorf("apps.txt:%d: недопустимый символ в id %q (разрешены латиница, цифры, - и _)", lineNo, app.ID)
			}
		}
		switch {
		case strings.EqualFold(parts[3], "repo"):
			app.Source = Repo
		case strings.EqualFold(parts[3], "aur"):
			app.Source = AUR
		default:
			return nil, fmt.Errorf("apps.txt:%d: источник должен быть repo или AUR, а не %q", lineNo, parts[3])
		}
		if len(parts) >= 5 {
			app.DockItem = parts[4]
		}
		if len(parts) == 6 {
			app.Pin = parts[5]
		}
		if prev, ok := ids[app.ID]; ok {
			return nil, fmt.Errorf("apps.txt:%d: id %q уже указан в строке %d", lineNo, app.ID, prev)
		}
		if prev, ok := pkgs[app.Package]; ok {
			return nil, fmt.Errorf("apps.txt:%d: пакет %q уже указан в строке %d", lineNo, app.Package, prev)
		}
		if app.DockItem != "" {
			if prev, ok := docks[app.DockItem]; ok {
				return nil, fmt.Errorf("apps.txt:%d: лаунчер %q уже указан в строке %d", lineNo, app.DockItem, prev)
			}
			docks[app.DockItem] = lineNo
		}
		if app.Pin != "" {
			if prev, ok := pins[app.Pin]; ok {
				return nil, fmt.Errorf("apps.txt:%d: закрепление %q уже указано в строке %d", lineNo, app.Pin, prev)
			}
			pins[app.Pin] = lineNo
		}
		ids[app.ID] = lineNo
		pkgs[app.Package] = lineNo
		apps = append(apps, app)
	}
	if len(apps) == 0 {
		return nil, fmt.Errorf("apps.txt: список приложений пуст")
	}
	return apps, nil
}

// Environment is a desktop environment offered on the first screen.
type Environment struct {
	ID          string
	Name        string
	Description string
}

// Environments lists the supported desktop environments.
var Environments = []Environment{
	{
		ID:          "cinnamon",
		Name:        "Cinnamon",
		Description: "верхняя панель 40px, тема Adwaita-dark + Papirus-Dark, твои апплеты",
	},
}

// CinnamonPackages is the base package set installed when Cinnamon is chosen:
// the desktop itself plus the themes and icon set its look depends on.
var CinnamonPackages = []string{
	"cinnamon",
	"cinnamon-control-center",
	"cinnamon-screensaver",
	"cinnamon-session",
	"cinnamon-settings-daemon",
	"cinnamon-translations",
	"nemo",
	"dconf",
	"gnome-themes-extra",
	"papirus-icon-theme",
}

// AppByID returns the application with the given ID.
func AppByID(id string) (App, bool) {
	for _, a := range Apps {
		if a.ID == id {
			return a, true
		}
	}
	return App{}, false
}
