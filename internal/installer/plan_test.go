package installer

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"my_app_installer/assets"
	"my_app_installer/internal/catalog"
)

func allApps() map[string]bool {
	m := map[string]bool{}
	for _, a := range catalog.Apps {
		m[a.ID] = true
	}
	return m
}

func fullSelection() Selection {
	return Selection{
		Environments: []string{"cinnamon"},
		Apps:         allApps(),
		PlankConfig:  true,
		AlbertConfig: true,
		Autostart:    true,
		SuperKeys:    true,
		DryRun:       true,
	}
}

func titles(plan *Plan) []string {
	out := make([]string, len(plan.Steps))
	for i, s := range plan.Steps {
		out[i] = s.Title
	}
	return out
}

func hasPrefix(list []string, prefix string) bool {
	for _, s := range list {
		if strings.HasPrefix(s, prefix) {
			return true
		}
	}
	return false
}

func contains(list []string, want string) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}
	return false
}

func TestBuildPlanFull(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	plan, err := BuildPlan(fullSelection())
	if err != nil {
		t.Fatalf("BuildPlan: %v", err)
	}

	// Cinnamon core + themes are always installed.
	for _, want := range []string{"cinnamon", "nemo", "dconf", "gnome-themes-extra", "papirus-icon-theme"} {
		if !contains(plan.RepoPackages, want) {
			t.Errorf("repo packages missing %q: %v", want, plan.RepoPackages)
		}
	}
	// Repo apps.
	for _, want := range []string{"firefox", "obsidian", "mpv", "steam", "qbittorrent", "plank", "velocitty"} {
		if !contains(plan.RepoPackages, want) {
			t.Errorf("repo packages missing app %q: %v", want, plan.RepoPackages)
		}
	}
	// Nothing from AUR may leak into the repo list and vice versa.
	for _, aurOnly := range []string{"rscode-bin", "solidcraft-bin", "photocraft-bin", "wordcraft-bin", "albert-bin"} {
		if contains(plan.RepoPackages, aurOnly) {
			t.Errorf("AUR package %q found in repo list", aurOnly)
		}
		if !contains(plan.AURPackages, aurOnly) {
			t.Errorf("AUR packages missing %q: %v", aurOnly, plan.AURPackages)
		}
	}
	if len(plan.AURPackages) != 5 {
		t.Errorf("AUR packages = %v, want 5 entries", plan.AURPackages)
	}

	ts := titles(plan)
	wantTitles := []string{
		"AUR-помощник yay",
		"Multilib для Steam",
		"Пакеты репозиториев",
		"Пакеты AUR",
		"Резервная копия конфигов",
		"Панель и тема Cinnamon",
		"Хоткей Albert: Alt+Space",
		"Хоткеи Super+",
		"Конфиг Albert",
		"Конфиг Plank",
		"Автозапуск",
	}
	if len(ts) != len(wantTitles) {
		t.Fatalf("steps = %v, want %d steps %v", ts, len(wantTitles), wantTitles)
	}
	for i, want := range wantTitles {
		if i < 2 || i >= 4 {
			if ts[i] != want {
				t.Errorf("step[%d] = %q, want %q", i, ts[i], want)
			}
		} else if !strings.HasPrefix(ts[i], want) {
			t.Errorf("step[%d] = %q, want prefix %q", i, ts[i], want)
		}
	}

	actions := strings.Join(plan.Actions, "\n")
	for _, want := range []string{
		"Панель и тема Cinnamon (авто)",
		"Освободить Alt+Space под Albert (авто)",
		"Хоткеи Super+",
		"Конфиг Albert (hotkey=Alt+Space)",
		"Конфиг Plank: док (Firefox, Velocitty, RSCode, SolidCraft, Obsidian)",
		"Автозапуск: Albert, Plank",
	} {
		if !strings.Contains(actions, want) {
			t.Errorf("actions missing %q:\n%s", want, actions)
		}
	}
	if !strings.Contains(plan.BackupDir, filepath.Join(".local", "state", "my_app_installer", "backups")) {
		t.Errorf("unexpected backup dir %q", plan.BackupDir)
	}
}

func TestBuildPlanWithoutEnvironment(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	// No environment, but apps selected: Cinnamon packages and steps are
	// skipped, Cinnamon-only Super+ keys are ignored, app configs still work.
	sel := Selection{
		Apps:         map[string]bool{"firefox": true, "steam": true, "albert": true},
		AlbertConfig: true,
		SuperKeys:    true, // must be ignored without Cinnamon
	}
	plan, err := BuildPlan(sel)
	if err != nil {
		t.Fatalf("BuildPlan: %v", err)
	}
	for _, p := range catalog.CinnamonPackages {
		if contains(plan.RepoPackages, p) {
			t.Errorf("Cinnamon package %q must not be installed without environment", p)
		}
	}
	for _, want := range []string{"firefox", "steam"} {
		if !contains(plan.RepoPackages, want) {
			t.Errorf("repo missing %q: %v", want, plan.RepoPackages)
		}
	}
	if len(plan.AURPackages) != 1 || plan.AURPackages[0] != "albert-bin" {
		t.Errorf("AUR = %v, want [albert-bin]", plan.AURPackages)
	}
	ts := titles(plan)
	wantTitles := []string{
		"AUR-помощник yay",
		"Multilib для Steam",
		"Пакеты репозиториев",
		"Пакеты AUR",
		"Резервная копия конфигов",
		"Конфиг Albert",
	}
	if len(ts) != len(wantTitles) {
		t.Fatalf("steps = %v, want %v", ts, wantTitles)
	}
	for i, want := range wantTitles {
		if (i == 2 || i == 3) && !strings.HasPrefix(ts[i], want) {
			t.Errorf("step[%d] = %q, want prefix %q", i, ts[i], want)
		} else if i != 2 && i != 3 && ts[i] != want {
			t.Errorf("step[%d] = %q, want %q", i, ts[i], want)
		}
	}
	if hasPrefix(ts, "Панель и тема Cinnamon") || hasPrefix(ts, "Хоткей Albert") || hasPrefix(ts, "Хоткеи Super+") {
		t.Errorf("Cinnamon steps leaked without environment: %v", ts)
	}
	if len(plan.Actions) != 1 || plan.Actions[0] != "Конфиг Albert (hotkey=Alt+Space)" {
		t.Errorf("actions = %v", plan.Actions)
	}
	if plan.BackupDir == "" {
		t.Error("backup step present, BackupDir must be set")
	}

	// No environment and no config changes at all: only packages, no backup.
	appsOnly, err := BuildPlan(Selection{Apps: map[string]bool{"firefox": true, "obsidian": true}})
	if err != nil {
		t.Fatalf("BuildPlan apps only: %v", err)
	}
	if got := titles(appsOnly); len(got) != 1 || !strings.HasPrefix(got[0], "Пакеты репозиториев") {
		t.Errorf("apps-only steps = %v", got)
	}
	if len(appsOnly.RepoPackages) != 2 || appsOnly.RepoPackages[0] != "firefox" || appsOnly.RepoPackages[1] != "obsidian" {
		t.Errorf("apps-only repo packages = %v", appsOnly.RepoPackages)
	}
	if appsOnly.BackupDir != "" {
		t.Errorf("apps-only plan must not back up configs: %q", appsOnly.BackupDir)
	}
	if len(appsOnly.Actions) != 0 {
		t.Errorf("apps-only actions = %v", appsOnly.Actions)
	}

	// AUR-only selection must not emit an empty repo package step.
	aurOnly, err := BuildPlan(Selection{Apps: map[string]bool{"rscode": true}})
	if err != nil {
		t.Fatalf("BuildPlan aur only: %v", err)
	}
	if hasPrefix(titles(aurOnly), "Пакеты репозиториев") {
		t.Errorf("empty repo package step must be skipped: %v", titles(aurOnly))
	}
	if len(aurOnly.RepoPackages) != 0 || len(aurOnly.AURPackages) != 1 {
		t.Errorf("repo=%v aur=%v", aurOnly.RepoPackages, aurOnly.AURPackages)
	}

	// Nothing selected at all is an error.
	if _, err := BuildPlan(Selection{}); err == nil {
		t.Fatal("expected error when neither environment nor apps are selected")
	}
}

func TestBuildPlanMinimal(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	plan, err := BuildPlan(Selection{Environments: []string{"cinnamon"}, Apps: map[string]bool{}})
	if err != nil {
		t.Fatalf("BuildPlan: %v", err)
	}
	if len(plan.AURPackages) != 0 {
		t.Errorf("AUR packages = %v, want none", plan.AURPackages)
	}
	for _, appPkg := range []string{"firefox", "obsidian", "mpv", "steam", "qbittorrent", "plank", "velocitty"} {
		if contains(plan.RepoPackages, appPkg) {
			t.Errorf("app package %q should not be selected", appPkg)
		}
	}
	ts := titles(plan)
	want := []string{"Пакеты репозиториев", "Резервная копия конфигов", "Панель и тема Cinnamon"}
	if len(ts) != len(want) {
		t.Fatalf("steps = %v, want %v", ts, want)
	}
	for i, w := range want {
		if i == 0 && !strings.HasPrefix(ts[i], w) {
			t.Errorf("step[%d] = %q, want prefix %q", i, ts[i], w)
		} else if i > 0 && ts[i] != w {
			t.Errorf("step[%d] = %q, want %q", i, ts[i], w)
		}
	}
	if len(plan.Actions) != 1 || plan.Actions[0] != "Панель и тема Cinnamon (авто)" {
		t.Errorf("actions = %v", plan.Actions)
	}
}

func TestBuildPlanFilteredSelection(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	sel := Selection{
		Environments: []string{"cinnamon"},
		Apps:         map[string]bool{"firefox": true, "obsidian": true, "plank": true, "albert": true},
		PlankConfig:  true,
		AlbertConfig: false,
		Autostart:    true,
		SuperKeys:    false,
	}
	plan, err := BuildPlan(sel)
	if err != nil {
		t.Fatalf("BuildPlan: %v", err)
	}
	if len(plan.AURPackages) != 1 || plan.AURPackages[0] != "albert-bin" {
		t.Errorf("AUR = %v, want [albert-bin]", plan.AURPackages)
	}
	for _, want := range []string{"firefox", "obsidian", "plank"} {
		if !contains(plan.RepoPackages, want) {
			t.Errorf("repo missing %q", want)
		}
	}
	for _, absent := range []string{"velocitty", "steam", "mpv", "qbittorrent"} {
		if contains(plan.RepoPackages, absent) {
			t.Errorf("repo should not contain %q", absent)
		}
	}
	ts := titles(plan)
	if hasPrefix(ts, "Multilib") {
		t.Errorf("no multilib step expected without steam: %v", ts)
	}
	if hasPrefix(ts, "Хоткеи Super+") {
		t.Errorf("no Super+ step expected when toggle is off: %v", ts)
	}
	if hasPrefix(ts, "Конфиг Albert") {
		t.Errorf("no Albert config step expected when toggle is off: %v", ts)
	}
	for _, want := range []string{"AUR-помощник yay", "Пакеты AUR", "Хоткей Albert: Alt+Space", "Конфиг Plank", "Автозапуск"} {
		if !hasPrefix(ts, want) {
			t.Errorf("steps missing %q: %v", want, ts)
		}
	}
	actions := strings.Join(plan.Actions, "\n")
	if !strings.Contains(actions, "Конфиг Plank: док (Firefox, Obsidian)") {
		t.Errorf("plank action should list only selected dock apps:\n%s", actions)
	}
	if strings.Contains(actions, "Velocitty") {
		t.Errorf("plank action must not mention unselected Velocitty:\n%s", actions)
	}
	if !strings.Contains(actions, "Автозапуск: Albert, Plank") {
		t.Errorf("autostart action wrong:\n%s", actions)
	}
}

func TestBuildPlanPlankWithoutDockApps(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	sel := Selection{
		Environments: []string{"cinnamon"},
		Apps:         map[string]bool{"plank": true},
		PlankConfig:  true,
		SuperKeys:    true,
	}
	plan, err := BuildPlan(sel)
	if err != nil {
		t.Fatalf("BuildPlan: %v", err)
	}
	if !hasPrefix(titles(plan), "Конфиг Plank") {
		t.Fatalf("plank config step missing: %v", titles(plan))
	}
	actions := strings.Join(plan.Actions, "\n")
	if !strings.Contains(actions, "лаунчеры не выбраны") {
		t.Errorf("expected empty dock note, got:\n%s", actions)
	}
}

func TestCatalogDockAssets(t *testing.T) {
	wantFiles := map[string]string{
		"firefox":    "firefox-2.dockitem",
		"velocitty":  "org.x.velocitty.dockitem",
		"rscode":     "com.rokartur.rscode.dockitem",
		"solidcraft": "io.tangencylabs.solidcraft.dockitem",
		"obsidian":   "obsidian.dockitem",
	}
	found := 0
	for _, app := range catalog.Apps {
		if app.DockItem == "" {
			continue
		}
		found++
		if want := wantFiles[app.ID]; want != app.DockItem {
			t.Errorf("app %q dock item = %q, want %q", app.ID, app.DockItem, want)
		}
		if _, err := assets.FS.ReadFile("plank/launchers/" + app.DockItem); err != nil {
			t.Errorf("catalog references missing launcher %q: %v", app.DockItem, err)
		}
	}
	if found != len(wantFiles) {
		t.Errorf("apps with dock item = %d, want %d", found, len(wantFiles))
	}
	for _, app := range catalog.Apps {
		if app.Pin == "" {
			continue
		}
		if !strings.HasSuffix(app.Pin, ".desktop") {
			t.Errorf("app %q pin %q must be a .desktop file", app.ID, app.Pin)
		}
	}
}

func TestPlankDconf(t *testing.T) {
	if got, want := plankDconf(nil), "[/]\ndock-items=@as []\ntheme='Transparent'\n"; got != want {
		t.Errorf("empty dock:\ngot  %q\nwant %q", got, want)
	}
	got := plankDconf([]string{"a.dockitem", "b.dockitem"})
	want := "[/]\ndock-items=['a.dockitem', 'b.dockitem']\ntheme='Transparent'\n"
	if got != want {
		t.Errorf("dock:\ngot  %q\nwant %q", got, want)
	}
}

func TestPatchPinnedApps(t *testing.T) {
	orig, err := assets.FS.ReadFile("cinnamon/spices/grouped-window-list@cinnamon.org/2.json")
	if err != nil {
		t.Fatalf("asset: %v", err)
	}
	pinned := func(data []byte) []string {
		t.Helper()
		var root struct {
			Pinned struct {
				Value []string `json:"value"`
			} `json:"pinned-apps"`
			MD5 string `json:"__md5__"`
		}
		if err := json.Unmarshal(data, &root); err != nil {
			t.Fatalf("patched JSON is invalid: %v", err)
		}
		if root.MD5 == "" {
			t.Errorf("__md5__ was lost")
		}
		return root.Pinned.Value
	}

	both := patchPinnedApps(orig, func(id string) bool { return id == "firefox" || id == "velocitty" })
	if got := pinned(both); strings.Join(got, ",") != "nemo.desktop,firefox.desktop,org.x.velocitty.desktop" {
		t.Errorf("both = %v", got)
	}
	none := patchPinnedApps(orig, func(string) bool { return false })
	if got := pinned(none); strings.Join(got, ",") != "nemo.desktop" {
		t.Errorf("none = %v", got)
	}
	onlyVelo := patchPinnedApps(orig, func(id string) bool { return id == "velocitty" })
	if got := pinned(onlyVelo); strings.Join(got, ",") != "nemo.desktop,org.x.velocitty.desktop" {
		t.Errorf("velocitty only = %v", got)
	}
	broken := []byte("{not json")
	if got := patchPinnedApps(broken, func(string) bool { return true }); string(got) != string(broken) {
		t.Errorf("invalid JSON must be returned unchanged")
	}
}

func TestMultilibConfig(t *testing.T) {
	sample := "[options]\nColor\n\n#[multilib]\n#Include = /etc/pacman.d/mirrorlist\n\n[extra]\n"
	if multilibEnabled(sample) {
		t.Fatal("commented multilib reported as enabled")
	}
	updated, changed := enableMultilibInConfig(sample)
	if !changed {
		t.Fatal("expected change")
	}
	if !multilibEnabled(updated) {
		t.Fatalf("multilib still disabled:\n%s", updated)
	}
	if !strings.Contains(updated, "\nInclude = /etc/pacman.d/mirrorlist\n") {
		t.Errorf("Include line was not uncommented:\n%s", updated)
	}
	if !strings.Contains(updated, "[extra]") {
		t.Errorf("rest of config damaged:\n%s", updated)
	}
	if again, changed := enableMultilibInConfig(updated); changed || again != updated {
		t.Errorf("second pass must be a no-op")
	}
	if now, changed := enableMultilibInConfig("[options]\n[multilib]\nInclude = /etc/pacman.d/mirrorlist\n"); changed {
		t.Errorf("enabled config must not change, got:\n%s", now)
	}
	// An unrelated commented section must not be touched.
	unrelated := "[options]\n#[multilib-test]\n#Include = /x\n"
	if out, changed := enableMultilibInConfig(unrelated); changed || out != unrelated {
		t.Errorf("unrelated section was changed:\n%s", out)
	}
}

func TestExecuteDryRunNoSideEffects(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	plan, err := BuildPlan(fullSelection())
	if err != nil {
		t.Fatalf("BuildPlan: %v", err)
	}
	events := make(chan Event, 4096)
	Execute(context.Background(), plan, events)
	close(events)

	var done *Event
	started, finished := 0, 0
	var logs []string
	for ev := range events {
		switch ev.Type {
		case EventLog:
			logs = append(logs, ev.Line)
		case EventStepStart:
			started++
		case EventStepDone:
			finished++
			if ev.Err != nil {
				t.Errorf("step %q failed in dry-run: %v", ev.Title, ev.Err)
			}
		case EventDone:
			e := ev
			done = &e
		}
	}
	if done == nil {
		t.Fatal("no EventDone received")
	}
	if done.Err != nil {
		t.Fatalf("dry-run failed: %v", done.Err)
	}
	if started != len(plan.Steps) || finished != len(plan.Steps) {
		t.Errorf("started=%d finished=%d, want %d", started, finished, len(plan.Steps))
	}
	// The dry-run must not touch the filesystem at all.
	if _, err := os.Stat(filepath.Join(home, ".config")); !os.IsNotExist(err) {
		t.Errorf("dry-run created files under $HOME/.config (err=%v)", err)
	}
	if _, err := os.Stat(plan.BackupDir); !os.IsNotExist(err) {
		t.Errorf("dry-run created backup dir (err=%v)", err)
	}
	joined := strings.Join(logs, "\n")
	for _, want := range []string{
		"[dry-run] sudo pacman -S --needed --noconfirm",
		"dconf load /org/cinnamon/",
		"dconf write /org/cinnamon/desktop/keybindings/wm/activate-window-menu @as []",
		"dconf load /net/launchpad/plank/docks/dock1/",
		"записать " + filepath.Join(home, ".config", "albert", "config"),
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("dry-run log missing %q\n--- log ---\n%s", want, joined)
		}
	}
}

func TestExecuteStopsOnErrorAndOnCancel(t *testing.T) {
	ran := 0
	plan := &Plan{
		Selection: Selection{DryRun: true},
		Steps: []Step{
			{Title: "первый", Run: func(ctx context.Context, r *Runner) error { ran++; return nil }},
			{Title: "второй", Run: func(ctx context.Context, r *Runner) error { ran++; return context.Canceled }},
			{Title: "третий", Run: func(ctx context.Context, r *Runner) error { ran++; return nil }},
		},
	}
	events := make(chan Event, 100)
	Execute(context.Background(), plan, events)
	close(events)
	var done *Event
	for ev := range events {
		if ev.Type == EventDone {
			e := ev
			done = &e
		}
	}
	if done == nil || done.Err == nil {
		t.Fatalf("expected error in EventDone, got %+v", done)
	}
	if !strings.Contains(done.Err.Error(), "второй") {
		t.Errorf("error should name the failed step: %v", done.Err)
	}
	if ran != 2 {
		t.Errorf("steps executed = %d, want 2 (third must not run)", ran)
	}

	// Already cancelled context: nothing runs, Done still arrives.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	events2 := make(chan Event, 100)
	ran = 0
	Execute(ctx, plan, events2)
	close(events2)
	done = nil
	for ev := range events2 {
		if ev.Type == EventDone {
			e := ev
			done = &e
		}
	}
	if done == nil || done.Err == nil {
		t.Fatalf("expected cancel error in EventDone, got %+v", done)
	}
	if ran != 0 {
		t.Errorf("no steps should run on a cancelled context, ran=%d", ran)
	}
}

func TestLineWriter(t *testing.T) {
	var got []string
	w := &lineWriter{emit: func(s string) { got = append(got, s) }}
	chunks := []string{"\x1b[32mhello\x1b[0m\nwor", "ld\r\n", "progress 10%\rprogress 100%\n", "   \n", "tail"}
	for _, c := range chunks {
		if _, err := w.Write([]byte(c)); err != nil {
			t.Fatalf("Write: %v", err)
		}
	}
	w.Flush()
	want := []string{"hello", "world", "progress 100%", "tail"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestRunBackupWithFakeDconf(t *testing.T) {
	home := t.TempDir()
	backupDir := filepath.Join(t.TempDir(), "backup")
	write := func(rel, content string) {
		t.Helper()
		p := filepath.Join(home, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(".config/albert/config", "albert-config")
	write(".config/plank/dock1/launchers/a.dockitem", "dockitem")
	write(".config/cinnamon/spices/x@y/1.json", "{\"spice\":true}")
	write(".config/autostart/albert.desktop", "autostart-albert")

	fakeBin := t.TempDir()
	script := "#!/bin/sh\nif [ \"$1\" = \"dump\" ]; then echo \"[fake-dump $2]\"; exit 0; fi\nexit 1\n"
	if err := os.WriteFile(filepath.Join(fakeBin, "dconf"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", fakeBin+string(os.PathListSeparator)+os.Getenv("PATH"))

	r := &Runner{Out: func(string) {}}
	if err := runBackup(context.Background(), r, home, backupDir, fullSelection()); err != nil {
		t.Fatalf("runBackup: %v", err)
	}
	read := func(rel string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(backupDir, filepath.FromSlash(rel)))
		if err != nil {
			t.Errorf("backup missing %s: %v", rel, err)
			return ""
		}
		return string(data)
	}
	if got := read(".config/albert/config"); got != "albert-config" {
		t.Errorf("albert backup = %q", got)
	}
	if got := read(".config/plank/dock1/launchers/a.dockitem"); got != "dockitem" {
		t.Errorf("plank backup = %q", got)
	}
	if got := read(".config/cinnamon/spices/x@y/1.json"); got != `{"spice":true}` {
		t.Errorf("spices backup = %q", got)
	}
	if got := read(".config/autostart/albert.desktop"); got != "autostart-albert" {
		t.Errorf("autostart backup = %q", got)
	}
	if _, err := os.Stat(filepath.Join(backupDir, ".config/autostart/plank.desktop")); !os.IsNotExist(err) {
		t.Errorf("missing source file must not appear in backup")
	}
	if got := read("cinnamon.dconf"); got != "[fake-dump /org/cinnamon/]\n" {
		t.Errorf("cinnamon dconf dump = %q", got)
	}
	if got := read("plank.dconf"); got != "[fake-dump /net/launchpad/plank/]\n" {
		t.Errorf("plank dconf dump = %q", got)
	}

	// Dry-run: no backup directory is created.
	dryBackup := filepath.Join(t.TempDir(), "dry-backup")
	rDry := &Runner{DryRun: true, Out: func(string) {}}
	if err := runBackup(context.Background(), rDry, home, dryBackup, fullSelection()); err != nil {
		t.Fatalf("dry runBackup: %v", err)
	}
	if _, err := os.Stat(dryBackup); !os.IsNotExist(err) {
		t.Errorf("dry-run created backup dir")
	}

	// Without Cinnamon only the touched parts are backed up: no cinnamon
	// dump and no spices tree.
	partialBackup := filepath.Join(t.TempDir(), "partial-backup")
	sel := Selection{Apps: map[string]bool{"firefox": true, "albert": true}, AlbertConfig: true}
	if err := runBackup(context.Background(), r, home, partialBackup, sel); err != nil {
		t.Fatalf("partial runBackup: %v", err)
	}
	if _, err := os.Stat(filepath.Join(partialBackup, ".config/albert/config")); err != nil {
		t.Errorf("albert config must be backed up: %v", err)
	}
	for _, absent := range []string{"cinnamon.dconf", "plank.dconf", ".config/cinnamon/spices/x@y/1.json", ".config/plank/dock1/launchers/a.dockitem", ".config/autostart/albert.desktop"} {
		if _, err := os.Stat(filepath.Join(partialBackup, filepath.FromSlash(absent))); !os.IsNotExist(err) {
			t.Errorf("unexpected backup entry %q", absent)
		}
	}
}

func TestRunnerWriteFilePreservesSymlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "real.conf")
	if err := os.WriteFile(target, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link.conf")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	r := &Runner{}
	if err := r.WriteFile(link, []byte("new"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	fi, err := os.Lstat(link)
	if err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("symlink was replaced: mode=%v err=%v", fi.Mode(), err)
	}
	data, err := os.ReadFile(target)
	if err != nil || string(data) != "new" {
		t.Errorf("target content = %q, err=%v", data, err)
	}

	// Regular file is written atomically with the requested mode, no temp left.
	regular := filepath.Join(dir, "sub", "regular.conf")
	if err := r.WriteFile(regular, []byte("abc"), 0o640); err != nil {
		t.Fatalf("WriteFile regular: %v", err)
	}
	fi, err = os.Stat(regular)
	if err != nil || fi.Mode().Perm() != 0o640 {
		t.Errorf("mode = %v, err=%v", fi.Mode().Perm(), err)
	}
	if _, err := os.Stat(regular + ".tmp-installer"); !os.IsNotExist(err) {
		t.Errorf("temp file left behind")
	}
}
