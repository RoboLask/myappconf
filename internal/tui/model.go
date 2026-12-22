package tui

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"my_app_installer/internal/catalog"
	"my_app_installer/internal/installer"
)

type screen int

const (
	screenEnv screen = iota
	screenApps
	screenOpts
	screenConfirm
	screenInstall
)

type stepStatus int

const (
	statusPending stepStatus = iota
	statusRunning
	statusDone
	statusFailed
)

type optItem struct {
	Key   string
	Title string
	Desc  string
	Value bool
}

// Model is the Bubble Tea model of the installer TUI.
type Model struct {
	screen        screen
	width, height int
	dryRun        bool

	envCursor  int
	envChecked []bool

	appCursor  int
	appChecked []bool

	optCursor int
	optItems  []optItem
	optValues map[string]bool // remembers toggles when the option list is rebuilt

	confirmScroll int
	statusMsg     string

	plan         *installer.Plan
	installCh    chan installer.Event
	cancel       context.CancelFunc
	stepTitles   []string
	stepStatuses []stepStatus
	logLines     []string
	logOffset    int
	finished     bool
	installErr   error
	cancelling   bool
	sudoBusy     bool
	logFile      *os.File
	logPath      string
}

type eventMsg installer.Event
type sudoDoneMsg struct{ err error }
type installStartedMsg struct{}

// New builds the initial model: environment screen, all apps pre-selected.
func New(dryRun bool) *Model {
	m := &Model{
		screen:     screenEnv,
		width:      80,
		height:     24,
		dryRun:     dryRun,
		envChecked: make([]bool, len(catalog.Environments)),
		appChecked: make([]bool, len(catalog.Apps)),
		optValues:  map[string]bool{},
	}
	for i := range m.appChecked {
		m.appChecked[i] = true
	}
	return m
}

// Init implements tea.Model.
func (m *Model) Init() tea.Cmd { return nil }

// Close releases the log file. Safe to call multiple times.
func (m *Model) Close() {
	if m.logFile != nil {
		_ = m.logFile.Close()
		m.logFile = nil
	}
}

// Update implements tea.Model.
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		if m.width < 1 {
			m.width = 80
		}
		if m.height < 1 {
			m.height = 24
		}
		return m, nil

	case sudoDoneMsg:
		m.sudoBusy = false
		if msg.err != nil {
			m.statusMsg = "sudo: не удалось получить права (" + msg.err.Error() + "). Установка не запущена."
			return m, nil
		}
		return m.beginInstall()

	case installStartedMsg:
		return m, nil

	case eventMsg:
		if m.screen != screenInstall {
			return m, nil
		}
		ev := installer.Event(msg)
		m.handleEvent(ev)
		if ev.Type == installer.EventDone {
			return m, nil
		}
		return m, waitForEvent(m.installCh)

	case tea.KeyMsg:
		return m.handleKey(msg)
	}
	return m, nil
}

func (m *Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if msg.Type == tea.KeyCtrlC {
		if m.screen == screenInstall && !m.finished {
			if m.cancel != nil && !m.cancelling {
				m.cancelling = true
				m.cancel()
				m.appendLog("Отмена установки…")
			}
			return m, nil
		}
		return m, tea.Quit
	}
	switch m.screen {
	case screenEnv:
		return m.updateEnv(msg)
	case screenApps:
		return m.updateApps(msg)
	case screenOpts:
		return m.updateOpts(msg)
	case screenConfirm:
		return m.updateConfirm(msg)
	case screenInstall:
		return m.updateInstall(msg)
	}
	return m, nil
}

func keyIsUp(k tea.KeyMsg) bool {
	return k.Type == tea.KeyUp || k.String() == "k"
}

func keyIsDown(k tea.KeyMsg) bool {
	return k.Type == tea.KeyDown || k.String() == "j"
}

func keyIsToggle(k tea.KeyMsg) bool {
	return k.Type == tea.KeyTab || k.String() == " "
}

func keyIsBack(k tea.KeyMsg) bool {
	return k.Type == tea.KeyEsc || k.Type == tea.KeyBackspace
}

func wrapIndex(i, n int) int {
	if n <= 0 {
		return 0
	}
	i %= n
	if i < 0 {
		i += n
	}
	return i
}

func (m *Model) updateEnv(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case keyIsUp(k):
		m.envCursor = wrapIndex(m.envCursor-1, len(catalog.Environments))
	case keyIsDown(k):
		m.envCursor = wrapIndex(m.envCursor+1, len(catalog.Environments))
	case keyIsToggle(k):
		if len(m.envChecked) > 0 {
			m.envChecked[m.envCursor] = !m.envChecked[m.envCursor]
			m.statusMsg = ""
		}
	case k.Type == tea.KeyEnter:
		// Selecting no environment is allowed: Enter with nothing checked
		// skips desktop configuration and installs only the chosen apps.
		m.statusMsg = ""
		m.screen = screenApps
	}
	return m, nil
}

func (m *Model) updateApps(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case keyIsUp(k):
		m.appCursor = wrapIndex(m.appCursor-1, len(catalog.Apps))
	case keyIsDown(k):
		m.appCursor = wrapIndex(m.appCursor+1, len(catalog.Apps))
	case keyIsToggle(k):
		if len(m.appChecked) > 0 {
			m.appChecked[m.appCursor] = !m.appChecked[m.appCursor]
		}
	case k.Type == tea.KeyEnter:
		m.rebuildOptions()
		m.optCursor = 0
		m.statusMsg = ""
		m.screen = screenOpts
	case keyIsBack(k):
		m.statusMsg = ""
		m.screen = screenEnv
	}
	return m, nil
}

func (m *Model) updateOpts(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case keyIsUp(k):
		m.optCursor = wrapIndex(m.optCursor-1, len(m.optItems))
	case keyIsDown(k):
		m.optCursor = wrapIndex(m.optCursor+1, len(m.optItems))
	case keyIsToggle(k):
		if len(m.optItems) > 0 {
			it := &m.optItems[m.optCursor]
			it.Value = !it.Value
			m.optValues[it.Key] = it.Value
		}
	case k.Type == tea.KeyEnter:
		plan, err := installer.BuildPlan(m.selection())
		if err != nil {
			m.statusMsg = err.Error()
			return m, nil
		}
		m.plan = plan
		m.statusMsg = ""
		m.confirmScroll = 0
		m.screen = screenConfirm
	case keyIsBack(k):
		m.statusMsg = ""
		m.screen = screenApps
	}
	return m, nil
}

func (m *Model) updateConfirm(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case keyIsUp(k):
		m.scrollConfirm(-1)
	case keyIsDown(k):
		m.scrollConfirm(1)
	case k.Type == tea.KeyPgUp:
		m.scrollConfirm(-m.confirmPageSize())
	case k.Type == tea.KeyPgDown:
		m.scrollConfirm(m.confirmPageSize())
	case k.Type == tea.KeyHome:
		m.confirmScroll = 0
	case k.Type == tea.KeyEnd:
		m.confirmScroll = m.summaryMaxScroll()
	case k.Type == tea.KeyEnter:
		if m.sudoBusy || m.plan == nil {
			return m, nil
		}
		if m.dryRun {
			return m.beginInstall()
		}
		m.sudoBusy = true
		m.statusMsg = ""
		cmd := exec.Command("sudo", "-v")
		return m, tea.ExecProcess(cmd, func(err error) tea.Msg {
			return sudoDoneMsg{err: err}
		})
	case keyIsBack(k):
		if m.sudoBusy {
			return m, nil
		}
		m.statusMsg = ""
		m.screen = screenOpts
	}
	return m, nil
}

func (m *Model) updateInstall(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.finished {
		switch k.Type {
		case tea.KeyEnter, tea.KeyEsc:
			return m, tea.Quit
		}
		if k.String() == "q" {
			return m, tea.Quit
		}
	}
	page := m.installLogHeight()
	switch {
	case k.Type == tea.KeyPgUp:
		m.scrollLog(page)
	case k.Type == tea.KeyPgDown:
		m.scrollLog(-page)
	case keyIsUp(k):
		m.scrollLog(1)
	case keyIsDown(k):
		m.scrollLog(-1)
	case k.Type == tea.KeyHome:
		m.logOffset = m.logMaxOffset()
	case k.Type == tea.KeyEnd:
		m.logOffset = 0
	}
	return m, nil
}

func (m *Model) scrollConfirm(delta int) {
	s := m.confirmScroll + delta
	if s < 0 {
		s = 0
	}
	if max := m.summaryMaxScroll(); s > max {
		s = max
	}
	m.confirmScroll = s
}

func (m *Model) scrollLog(delta int) {
	o := m.logOffset + delta
	if o < 0 {
		o = 0
	}
	if max := m.logMaxOffset(); o > max {
		o = max
	}
	m.logOffset = o
}

func (m *Model) hasEnv(id string) bool {
	for i, e := range catalog.Environments {
		if e.ID == id && m.envChecked[i] {
			return true
		}
	}
	return false
}

func (m *Model) hasApp(id string) bool {
	for i, a := range catalog.Apps {
		if a.ID == id {
			return m.appChecked[i]
		}
	}
	return false
}

func (m *Model) selectedApps() map[string]bool {
	out := map[string]bool{}
	for i, a := range catalog.Apps {
		if m.appChecked[i] {
			out[a.ID] = true
		}
	}
	return out
}

// rebuildOptions builds the parameter list for the current app selection.
// Toggles the user already changed keep their values.
func (m *Model) rebuildOptions() {
	sel := m.selectedApps()
	items := make([]optItem, 0, 4)
	add := func(key, title, desc string) {
		v, ok := m.optValues[key]
		if !ok {
			v = true
		}
		items = append(items, optItem{Key: key, Title: title, Desc: desc, Value: v})
	}
	if sel["plank"] {
		add("plank_config", "Конфиг Plank", "Док, тема Transparent и лаунчеры выбранных приложений")
	}
	if sel["albert"] {
		add("albert_config", "Конфиг Albert", "Настройки окна и hotkey=Alt+Space")
	}
	if sel["albert"] || sel["plank"] {
		add("autostart", "Автозапуск", "Добавить выбранные Albert / Plank в ~/.config/autostart")
	}
	if m.hasEnv("cinnamon") {
		add("super_keys", "Хоткеи Super+", "Super+W → firefox, Super+Q → velocitty, Super+C → закрыть окно")
	}
	m.optItems = items
	if m.optCursor >= len(items) {
		m.optCursor = len(items) - 1
	}
	if m.optCursor < 0 {
		m.optCursor = 0
	}
}

func (m *Model) selection() installer.Selection {
	var envs []string
	for i, e := range catalog.Environments {
		if m.envChecked[i] {
			envs = append(envs, e.ID)
		}
	}
	sel := installer.Selection{
		Environments: envs,
		Apps:         m.selectedApps(),
		DryRun:       m.dryRun,
	}
	for _, it := range m.optItems {
		switch it.Key {
		case "plank_config":
			sel.PlankConfig = it.Value
		case "albert_config":
			sel.AlbertConfig = it.Value
		case "autostart":
			sel.Autostart = it.Value
		case "super_keys":
			sel.SuperKeys = it.Value
		}
	}
	return sel
}

func (m *Model) beginInstall() (tea.Model, tea.Cmd) {
	m.screen = screenInstall
	m.statusMsg = ""
	m.finished = false
	m.installErr = nil
	m.cancelling = false
	m.logLines = nil
	m.logOffset = 0
	m.stepTitles = make([]string, len(m.plan.Steps))
	m.stepStatuses = make([]stepStatus, len(m.plan.Steps))
	for i, st := range m.plan.Steps {
		m.stepTitles[i] = st.Title
	}
	ctx, cancel := context.WithCancel(context.Background())
	m.cancel = cancel
	ch := make(chan installer.Event, 256)
	m.installCh = ch
	m.openLogFile()
	plan := m.plan
	go func() {
		installer.Execute(ctx, plan, ch)
		close(ch)
	}()
	return m, waitForEvent(ch)
}

func waitForEvent(ch <-chan installer.Event) tea.Cmd {
	return func() tea.Msg {
		ev, ok := <-ch
		if !ok {
			return nil
		}
		return eventMsg(ev)
	}
}

func (m *Model) handleEvent(ev installer.Event) {
	switch ev.Type {
	case installer.EventLog:
		m.appendLog(ev.Line)

	case installer.EventStepStart:
		if ev.StepIndex >= 0 && ev.StepIndex < len(m.stepStatuses) {
			m.stepStatuses[ev.StepIndex] = statusRunning
		}
		m.appendLog("▶ " + ev.Title)

	case installer.EventStepDone:
		if ev.StepIndex >= 0 && ev.StepIndex < len(m.stepStatuses) {
			if ev.Err != nil {
				m.stepStatuses[ev.StepIndex] = statusFailed
			} else {
				m.stepStatuses[ev.StepIndex] = statusDone
			}
		}
		if ev.Err != nil {
			m.appendLog("✗ " + ev.Title + " — " + ev.Err.Error())
		} else {
			m.appendLog("✓ " + ev.Title)
		}

	case installer.EventDone:
		m.finished = true
		m.installErr = ev.Err
		m.cancelling = false
		if ev.Err != nil {
			m.appendLog("✗ Установка прервана: " + ev.Err.Error())
		} else {
			m.appendLog("✓ Готово")
		}
		if m.cancel != nil {
			m.cancel()
			m.cancel = nil
		}
		m.Close()
		m.logOffset = 0
	}
}

func (m *Model) appendLog(line string) {
	if m.logFile != nil {
		fmt.Fprintln(m.logFile, line)
	}
	m.logLines = append(m.logLines, wrapLine(line, m.contentWidth())...)
}

func (m *Model) openLogFile() {
	home, err := os.UserHomeDir()
	if err != nil {
		return
	}
	dir := filepath.Join(home, ".local", "state", "my_app_installer", "logs")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}
	p := filepath.Join(dir, "install-"+time.Now().Format("20060102-150405")+".log")
	f, err := os.Create(p)
	if err != nil {
		return
	}
	m.logFile = f
	m.logPath = p
	if m.dryRun {
		fmt.Fprintln(f, "[dry-run] команды и запись файлов не выполняются")
	}
}
