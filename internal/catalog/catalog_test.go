package catalog

import (
	"strings"
	"testing"
)

func TestCatalogIsConsistent(t *testing.T) {
	ids := map[string]bool{}
	pkgs := map[string]bool{}
	docks := map[string]bool{}
	pins := map[string]bool{}
	for _, a := range Apps {
		if a.ID == "" || a.Name == "" || a.Package == "" {
			t.Errorf("incomplete app entry: %+v", a)
		}
		if ids[a.ID] {
			t.Errorf("duplicate app ID %q", a.ID)
		}
		ids[a.ID] = true
		if pkgs[a.Package] {
			t.Errorf("duplicate package %q", a.Package)
		}
		pkgs[a.Package] = true
		if a.Source != Repo && a.Source != AUR {
			t.Errorf("app %q has unknown source %q", a.ID, a.Source)
		}
		if a.DockItem != "" {
			if docks[a.DockItem] {
				t.Errorf("duplicate dock item %q", a.DockItem)
			}
			docks[a.DockItem] = true
		}
		if a.Pin != "" {
			if pins[a.Pin] {
				t.Errorf("duplicate panel pin %q", a.Pin)
			}
			pins[a.Pin] = true
		}
		if got, ok := AppByID(a.ID); !ok || got.Package != a.Package {
			t.Errorf("AppByID(%q) failed", a.ID)
		}
	}
	if _, ok := AppByID("nope"); ok {
		t.Error("AppByID found unknown app")
	}
	for _, want := range []string{"firefox", "rscode", "solidcraft", "obsidian", "photocraft", "mpv", "steam", "wordcraft", "qbittorrent", "albert", "plank", "velocitty"} {
		if !ids[want] {
			t.Errorf("catalog missing app %q", want)
		}
	}
	if len(Environments) == 0 || Environments[0].ID != "cinnamon" {
		t.Errorf("Cinnamon must be the first environment: %+v", Environments)
	}
	for _, p := range CinnamonPackages {
		if p == "" {
			t.Error("empty package in CinnamonPackages")
		}
	}
}

func TestEmbeddedAppsHaveDockAndPinMetadata(t *testing.T) {
	wantDock := map[string]string{
		"firefox":    "firefox-2.dockitem",
		"velocitty":  "org.x.velocitty.dockitem",
		"rscode":     "com.rokartur.rscode.dockitem",
		"solidcraft": "io.tangencylabs.solidcraft.dockitem",
		"obsidian":   "obsidian.dockitem",
	}
	gotDock := map[string]string{}
	wantPin := map[string]string{
		"firefox":   "firefox.desktop",
		"velocitty": "org.x.velocitty.desktop",
	}
	gotPin := map[string]string{}
	for _, a := range Apps {
		if a.DockItem != "" {
			gotDock[a.ID] = a.DockItem
		}
		if a.Pin != "" {
			gotPin[a.ID] = a.Pin
		}
	}
	for id, file := range wantDock {
		if gotDock[id] != file {
			t.Errorf("dock item for %q = %q, want %q", id, gotDock[id], file)
		}
	}
	for id, file := range wantPin {
		if gotPin[id] != file {
			t.Errorf("pin for %q = %q, want %q", id, gotPin[id], file)
		}
	}
	// Dock order follows the file order and matches the previous manifest.
	var order []string
	for _, a := range Apps {
		if a.DockItem != "" {
			order = append(order, a.ID)
		}
	}
	if got := strings.Join(order, ","); got != "firefox,velocitty,rscode,solidcraft,obsidian" {
		t.Errorf("dock order = %s", got)
	}
}

func TestParseApps(t *testing.T) {
	data := `
# comment
firefox | Firefox | firefox | repo | firefox-2.dockitem | firefox.desktop
tool | My Tool | my-tool-bin | aur
only | Only | only | Repo
`
	apps, err := parseApps([]byte(data))
	if err != nil {
		t.Fatalf("parseApps: %v", err)
	}
	if len(apps) != 3 {
		t.Fatalf("apps = %d, want 3", len(apps))
	}
	if a := apps[0]; a.ID != "firefox" || a.Name != "Firefox" || a.Package != "firefox" || a.Source != Repo || a.DockItem != "firefox-2.dockitem" || a.Pin != "firefox.desktop" {
		t.Errorf("firefox parsed as %+v", a)
	}
	if a := apps[1]; a.Source != AUR || a.DockItem != "" || a.Pin != "" {
		t.Errorf("aur app parsed as %+v", a)
	}
	if a := apps[2]; a.Source != Repo {
		t.Errorf("source must be case-insensitive: %+v", a)
	}

	bad := []struct {
		name string
		data string
	}{
		{"empty list", "# only comments\n\n"},
		{"too few fields", "id | Name | pkg\n"},
		{"too many fields", "id | Name | pkg | repo | a | b | c\n"},
		{"missing id", " | Name | pkg | repo\n"},
		{"missing name", "id |  | pkg | repo\n"},
		{"missing package", "id | Name |  | repo\n"},
		{"bad id", "bad id | Name | pkg | repo\n"},
		{"bad source", "id | Name | pkg | flatpak\n"},
		{"duplicate id", "a | A | pa | repo\nb | B | pb | repo\na | C | pc | repo\n"},
		{"duplicate package", "a | A | pa | repo\nb | B | pa | repo\n"},
		{"duplicate dock item", "a | A | pa | repo | x.dockitem\nb | B | pb | repo | x.dockitem\n"},
		{"duplicate pin", "a | A | pa | repo | | x.desktop\nb | B | pb | repo | | x.desktop\n"},
	}
	for _, tc := range bad {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := parseApps([]byte(tc.data)); err == nil {
				t.Errorf("expected an error for %q", tc.data)
			}
		})
	}
}
