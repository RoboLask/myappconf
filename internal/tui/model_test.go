package tui

import (
	"context"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"my_app_installer/internal/catalog"
	"my_app_installer/internal/installer"
)

func press(m *Model, k tea.KeyType) {
	m.Update(tea.KeyMsg{Type: k})
}

func passEnv(t *testing.T, m *Model) {
	t.Helper()
	press(m, tea.KeyTab)
	if !m.envChecked[0] {
		t.Fatal("Tab did not check Cinnamon")
	}
	press(m, tea.KeyEnter)
	if m.screen != screenApps {
		t.Fatalf("screen = %v, want apps", m.screen)
	}
}

func appIndex(id string) int {
	for i, a := range catalog.Apps {
		if a.ID == id {
			return i
		}
	}
	panic("app not found in catalog: " + id)
}

func moveCursorTo(m *Model, target int) {
	for m.appCursor != target {
		if m.appCursor < target {
			press(m, tea.KeyDown)
		} else {
			press(m, tea.KeyUp)
		}
	}
}

func optionKeys(m *Model) []string {
	keys := make([]string, len(m.optItems))
	for i, it := range m.optItems {
		keys[i] = it.Key
	}
	return keys
}

func TestNewDefaults(t *testing.T) {
	m := New(true)
	if m.screen != screenEnv {
		t.Fatalf("initial screen = %v, want env", m.screen)
	}
	if len(m.envChecked) != 1 || m.envChecked[0] {
		t.Errorf("environment must start unchecked: %v", m.envChecked)
	}
	if len(m.appChecked) != len(catalog.Apps) || len(m.appChecked) == 0 {
		t.Fatalf("apps = %d, want %d", len(m.appChecked), len(catalog.Apps))
	}
	for i, ok := range m.appChecked {
		if !ok {
			t.Errorf("app %d must be selected by default", i)
		}
	}
}

func TestEnvCanBeSkipped(t *testing.T) {
	m := New(true)
	// Enter with nothing checked skips the desktop environment.
	press(m, tea.KeyEnter)
	if m.screen != screenApps {
		t.Fatal("Enter without a selected environment must open apps screen")
	}
	if m.statusMsg != "" {
		t.Errorf("unexpected status message: %q", m.statusMsg)
	}
	if envs := m.selection().Environments; len(envs) != 0 {
		t.Errorf("environments = %v, want none", envs)
	}
	// Back to env: Tab toggles Cinnamon on and off.
	press(m, tea.KeyEsc)
	if m.screen != screenEnv {
		t.Fatal("Esc on apps must return to environment screen")
	}
	press(m, tea.KeyTab)
	if !m.envChecked[0] {
		t.Fatal("Tab did not toggle environment")
	}
	press(m, tea.KeyEnter)
	if m.screen != screenApps {
		t.Fatal("Enter after selection must open apps screen")
	}
	if envs := m.selection().Environments; len(envs) != 1 || envs[0] != "cinnamon" {
		t.Errorf("environments = %v, want [cinnamon]", envs)
	}
	press(m, tea.KeyEsc)
	press(m, tea.KeyTab)
	if m.envChecked[0] {
		t.Fatal("Tab did not uncheck environment")
	}
	press(m, tea.KeyEnter)
	if m.screen != screenApps {
		t.Fatal("Enter after unchecking must open apps screen")
	}
	if envs := m.selection().Environments; len(envs) != 0 {
		t.Errorf("environments = %v, want none", envs)
	}
}

func TestAppsToggleAndPlanOptions(t *testing.T) {
	m := New(true)
	passEnv(t, m)

	// Uncheck Firefox and SolidCraft.
	press(m, tea.KeyTab)
	moveCursorTo(m, appIndex("solidcraft"))
	press(m, tea.KeyTab)
	if m.appChecked[appIndex("firefox")] || m.appChecked[appIndex("solidcraft")] {
		t.Fatalf("apps not toggled: %v", m.appChecked)
	}
	press(m, tea.KeyEnter)
	if m.screen != screenOpts {
		t.Fatalf("screen = %v, want opts", m.screen)
	}
	if got := strings.Join(optionKeys(m), ","); got != "plank_config,albert_config,autostart,super_keys" {
		t.Fatalf("option keys = %s", got)
	}
	for _, it := range m.optItems {
		if !it.Value {
			t.Errorf("option %s must default to on", it.Key)
		}
	}
	sel := m.selection()
	if sel.Apps["firefox"] || sel.Apps["solidcraft"] {
		t.Error("toggled-off apps still in selection")
	}
	if !sel.PlankConfig || !sel.AlbertConfig || !sel.Autostart || !sel.SuperKeys {
		t.Errorf("all toggles must default on: %+v", sel)
	}

	// Move to "super_keys", turn it off, confirm.
	press(m, tea.KeyDown)
	press(m, tea.KeyDown)
	press(m, tea.KeyDown)
	press(m, tea.KeyTab)
	press(m, tea.KeyEnter)
	if m.screen != screenConfirm || m.plan == nil {
		t.Fatalf("screen=%v plan=%v, want confirm with plan", m.screen, m.plan)
	}
	if m.plan.Selection.SuperKeys {
		t.Error("SuperKeys must be off in the plan")
	}
	actions := strings.Join(m.plan.Actions, "\n")
	if strings.Contains(actions, "Хоткеи Super+") {
		t.Errorf("Super+ action must be absent:\n%s", actions)
	}
	if !strings.Contains(actions, "Конфиг Plank: док (Velocitty, RSCode, Obsidian)") {
		t.Errorf("plank action wrong:\n%s", actions)
	}
}

func TestOptionsRebuiltForSelectedAppsAndKeepToggles(t *testing.T) {
	m := New(true)
	passEnv(t, m)

	// Initially all four options.
	press(m, tea.KeyEnter)
	if len(m.optItems) != 4 {
		t.Fatalf("options = %v", optionKeys(m))
	}
	// Turn off "super_keys" (last item).
	for i := 0; i < 3; i++ {
		press(m, tea.KeyDown)
	}
	press(m, tea.KeyTab)
	// Back to apps, uncheck Albert and Plank.
	press(m, tea.KeyEsc)
	if m.screen != screenApps {
		t.Fatal("Esc must go back to apps")
	}
	m.appChecked[appIndex("albert")] = false
	m.appChecked[appIndex("plank")] = false
	press(m, tea.KeyEnter)
	if got := strings.Join(optionKeys(m), ","); got != "super_keys" {
		t.Fatalf("options without albert/plank = %s, want only super_keys", got)
	}
	sel := m.selection()
	if sel.PlankConfig || sel.AlbertConfig || sel.Autostart {
		t.Errorf("irrelevant toggles must be off: %+v", sel)
	}
	if sel.SuperKeys {
		t.Error("super_keys toggle value must be remembered as off")
	}
	// Back, re-enable Albert and Plank: options return, remembered toggle stays off.
	press(m, tea.KeyEsc)
	m.appChecked[appIndex("albert")] = true
	m.appChecked[appIndex("plank")] = true
	press(m, tea.KeyEnter)
	if got := strings.Join(optionKeys(m), ","); got != "plank_config,albert_config,autostart,super_keys" {
		t.Fatalf("options restored = %s", got)
	}
	vals := map[string]bool{}
	for _, it := range m.optItems {
		vals[it.Key] = it.Value
	}
	if !vals["plank_config"] || !vals["albert_config"] || !vals["autostart"] {
		t.Errorf("other toggles must stay on: %v", vals)
	}
	if vals["super_keys"] {
		t.Error("super_keys must stay off after rebuild")
	}
}

func TestOptsRequiresPlanAndKeepsScreen(t *testing.T) {
	m := New(true)
	passEnv(t, m)
	press(m, tea.KeyEnter) // options
	press(m, tea.KeyEnter) // confirm -> plan built
	if m.screen != screenConfirm {
		t.Fatalf("screen = %v, want confirm", m.screen)
	}
	// Back to options and back to apps via Esc.
	press(m, tea.KeyEsc)
	if m.screen != screenOpts {
		t.Fatal("Esc on confirm must return to options")
	}
	press(m, tea.KeyEsc)
	if m.screen != screenApps {
		t.Fatal("Esc on options must return to apps")
	}
	press(m, tea.KeyEsc)
	if m.screen != screenEnv {
		t.Fatal("Esc on apps must return to environment")
	}
}

func TestNoEnvironmentOptionsAndSummary(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	m := New(true)
	press(m, tea.KeyEnter) // skip environment -> apps
	if m.screen != screenApps {
		t.Fatalf("screen = %v, want apps", m.screen)
	}
	press(m, tea.KeyEnter) // all apps -> options
	if m.screen != screenOpts {
		t.Fatalf("screen = %v, want opts", m.screen)
	}
	if got := strings.Join(optionKeys(m), ","); got != "plank_config,albert_config,autostart" {
		t.Fatalf("options without environment = %s", got)
	}
	if v := m.View(); strings.Contains(v, "Хоткеи Super+") || strings.Contains(v, "панель Cinnamon") {
		t.Errorf("Cinnamon-only options must not be shown without environment:\n%s", v)
	}
	press(m, tea.KeyEnter) // confirm
	if m.screen != screenConfirm || m.plan == nil {
		t.Fatalf("screen=%v plan=%v, want confirm with plan", m.screen, m.plan)
	}
	if m.plan.Selection.HasEnv("cinnamon") {
		t.Error("plan must not contain Cinnamon")
	}
	summary := strings.Join(m.summaryLines(), "\n")
	for _, want := range []string{"Окружение: —", "Конфиг Albert", "Конфиг Plank", "Автозапуск"} {
		if !strings.Contains(summary, want) {
			t.Errorf("summary missing %q:\n%s", want, summary)
		}
	}
	for _, absent := range []string{"Панель и тема Cinnamon", "Освободить Alt+Space", "Хоткеи Super+", "cinnamon"} {
		if strings.Contains(summary, absent) {
			t.Errorf("summary must not mention %q without environment:\n%s", absent, summary)
		}
	}
}

func TestInstallDryRunWithoutEnvironmentAndConfigs(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	m := New(true)
	press(m, tea.KeyEnter) // skip environment -> apps
	// Uncheck everything, then select only Firefox.
	for i := range catalog.Apps {
		press(m, tea.KeyTab)
		if i < len(catalog.Apps)-1 {
			press(m, tea.KeyDown)
		}
	}
	moveCursorTo(m, appIndex("firefox"))
	press(m, tea.KeyTab)
	if !m.appChecked[appIndex("firefox")] {
		t.Fatal("Firefox should be checked")
	}
	press(m, tea.KeyEnter) // options
	if len(m.optItems) != 0 {
		t.Fatalf("options = %v, want none for apps-only selection", optionKeys(m))
	}
	if v := m.View(); !strings.Contains(v, "Дополнительных настроек") {
		t.Errorf("empty options screen must explain there is nothing to configure:\n%s", v)
	}
	press(m, tea.KeyEnter) // confirm
	if m.screen != screenConfirm || m.plan == nil {
		t.Fatalf("screen=%v plan=%v, want confirm with plan", m.screen, m.plan)
	}
	summary := strings.Join(m.summaryLines(), "\n")
	if !strings.Contains(summary, "Окружение: —") || !strings.Contains(summary, "Пакеты (репозиторий): firefox") {
		t.Errorf("unexpected summary:\n%s", summary)
	}
	if strings.Contains(summary, "Резервная копия:") {
		t.Errorf("apps-only summary must not mention a backup:\n%s", summary)
	}
	press(m, tea.KeyEnter) // start dry-run
	if m.screen != screenInstall || m.installCh == nil {
		t.Fatalf("screen=%v ch=%v, want install screen", m.screen, m.installCh)
	}
	for ev := range m.installCh {
		m.handleEvent(ev)
		if ev.Type == installer.EventDone {
			break
		}
	}
	if !m.finished || m.installErr != nil {
		t.Fatalf("finished=%v err=%v", m.finished, m.installErr)
	}
	if len(m.stepTitles) != 1 || !strings.HasPrefix(m.stepTitles[0], "Пакеты репозиториев") {
		t.Errorf("steps = %v, want only repo packages", m.stepTitles)
	}
	v := m.View()
	if !strings.Contains(v, "Dry-run завершён") || strings.Contains(v, "Перезайди в сеанс Cinnamon") {
		t.Errorf("unexpected finished view:\n%s", v)
	}
}

func TestConfirmSummaryScrollAndView(t *testing.T) {
	m := New(true)
	passEnv(t, m)
	press(m, tea.KeyEnter) // options
	press(m, tea.KeyEnter) // confirm
	if m.screen != screenConfirm {
		t.Fatalf("screen = %v", m.screen)
	}
	v := m.View()
	if !strings.Contains(v, "Шаг 4 из 4") {
		t.Errorf("confirm view missing header:\n%s", v)
	}
	max := m.summaryMaxScroll()
	if max <= 0 {
		t.Skip("summary fits on 80x24; nothing to scroll")
	}
	// Top of summary.
	press(m, tea.KeyHome)
	if m.confirmScroll != 0 {
		t.Errorf("Home scroll = %d", m.confirmScroll)
	}
	top := m.View()
	if !strings.Contains(top, "Окружение: Cinnamon") {
		t.Errorf("top of summary missing environment line:\n%s", top)
	}
	// End shows the tail (backup path and dry-run note).
	press(m, tea.KeyEnd)
	if m.confirmScroll != max {
		t.Errorf("End scroll = %d, want %d", m.confirmScroll, max)
	}
	bottom := m.View()
	if !strings.Contains(bottom, "Резервная копия:") || !strings.Contains(bottom, "dry-run") {
		t.Errorf("bottom of summary missing tail:\n%s", bottom)
	}
	if !strings.Contains(bottom, "[") {
		t.Errorf("scroll indicator missing in footer:\n%s", bottom)
	}
	// PgUp/PgDn and arrows clamp.
	press(m, tea.KeyPgUp)
	if m.confirmScroll >= max {
		t.Errorf("PgUp did not scroll: %d (max %d)", m.confirmScroll, max)
	}
	press(m, tea.KeyPgDown)
	press(m, tea.KeyPgDown)
	if m.confirmScroll != max {
		t.Errorf("PgDown did not clamp to max: %d", m.confirmScroll)
	}
}

func TestInstallDryRunFlow(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	m := New(true)
	passEnv(t, m)
	press(m, tea.KeyEnter) // options
	press(m, tea.KeyEnter) // confirm -> plan built
	if m.screen != screenConfirm || m.plan == nil {
		t.Fatalf("screen=%v plan=%v, want confirm with plan", m.screen, m.plan)
	}
	if _, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter}); cmd == nil {
		t.Fatal("Enter on confirm must start installation")
	}
	if m.screen != screenInstall || m.installCh == nil {
		t.Fatalf("screen=%v ch=%v, want install screen", m.screen, m.installCh)
	}
	// Drain the execution channel the same way Update does on eventMsg.
	for ev := range m.installCh {
		m.handleEvent(ev)
		if ev.Type == installer.EventDone {
			break
		}
	}
	if !m.finished {
		t.Fatal("installation did not finish")
	}
	if m.installErr != nil {
		t.Fatalf("dry-run install failed: %v", m.installErr)
	}
	for i, st := range m.stepStatuses {
		if st != statusDone {
			t.Errorf("step %q status = %v, want done", m.stepTitles[i], st)
		}
	}
	if len(m.logLines) == 0 {
		t.Error("log is empty")
	}
	v := m.View()
	for _, want := range []string{"Dry-run завершён", "✓", "Журнал:", "Enter / q — выход"} {
		if !strings.Contains(v, want) {
			t.Errorf("finished view missing %q:\n%s", want, v)
		}
	}
	// Finished screen quits on Enter.
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("Enter on finished screen must return a command")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Error("Enter on finished screen must quit")
	}
}

func TestInstallErrorEventFlow(t *testing.T) {
	m := New(true)
	m.width, m.height = 80, 24
	m.screen = screenInstall
	m.plan = &installer.Plan{BackupDir: t.TempDir() + "/missing-backup"}
	m.stepTitles = []string{"Шаг А", "Шаг Б"}
	m.stepStatuses = []stepStatus{statusPending, statusPending}

	m.handleEvent(installer.Event{Type: installer.EventStepStart, StepIndex: 0, Title: "Шаг А"})
	m.handleEvent(installer.Event{Type: installer.EventLog, Line: "строка лога"})
	m.handleEvent(installer.Event{Type: installer.EventStepDone, StepIndex: 0, Title: "Шаг А"})
	m.handleEvent(installer.Event{Type: installer.EventStepStart, StepIndex: 1, Title: "Шаг Б"})
	m.handleEvent(installer.Event{Type: installer.EventStepDone, StepIndex: 1, Title: "Шаг Б", Err: errTest})
	m.handleEvent(installer.Event{Type: installer.EventDone, Err: errTest})

	if !m.finished {
		t.Fatal("not finished")
	}
	if m.stepStatuses[0] != statusDone || m.stepStatuses[1] != statusFailed {
		t.Errorf("statuses = %v", m.stepStatuses)
	}
	// While running, Ctrl+C must not quit; it only requests cancellation.
	m2 := New(true)
	m2.screen = screenInstall
	m2.stepTitles = []string{"Шаг"}
	m2.stepStatuses = []stepStatus{statusRunning}
	_, cancel := context.WithCancel(context.Background())
	defer cancel()
	m2.cancel = cancel
	_, cmd := m2.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	if cmd != nil {
		t.Error("Ctrl+C during installation must not quit immediately")
	}
	if !m2.cancelling {
		t.Error("Ctrl+C must mark installation as cancelling")
	}
	v := m.View()
	for _, want := range []string{"Установка прервана", "Шаг Б", "строка лога"} {
		if !strings.Contains(v, want) {
			t.Errorf("error view missing %q:\n%s", want, v)
		}
	}
}

type testErr struct{}

func (testErr) Error() string { return "тестовая ошибка" }

var errTest = testErr{}

func TestWrapAndTailHelpers(t *testing.T) {
	if got := wrapLine("abcdefghij", 4); strings.Join(got, "|") != "abcd|efgh|ij" {
		t.Errorf("wrapLine = %q", got)
	}
	if got := wrapLine("", 10); len(got) != 1 || got[0] != "" {
		t.Errorf("wrapLine empty = %q", got)
	}
	got := wrapLine("  • один два три", 10)
	if len(got) < 2 || !strings.HasPrefix(got[1], "  ") {
		t.Errorf("continuation must keep indent: %q", got)
	}
	for _, l := range got {
		if len([]rune(l)) > 10 {
			t.Errorf("line longer than width: %q", l)
		}
	}

	lines := []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j"}
	check := func(visible, offset int, want string) {
		t.Helper()
		if g := strings.Join(tailWindow(lines, visible, offset), ""); g != want {
			t.Errorf("tailWindow(%d,%d) = %q, want %q", visible, offset, g, want)
		}
	}
	check(3, 0, "hij")
	check(3, 2, "fgh")
	check(3, 100, "abc")
	check(5, 0, "fghij")
	if g := tailWindow([]string{"a", "b"}, 5, 0); strings.Join(g, "") != "ab" {
		t.Errorf("short tail = %q", g)
	}
	if g := tailWindow(nil, 5, 0); len(g) != 0 {
		t.Errorf("empty tail = %q", g)
	}
}
