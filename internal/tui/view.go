package tui

import (
	"fmt"
	"os"
	"strings"

	"my_app_installer/internal/catalog"
)

func (m *Model) contentWidth() int {
	w := m.width - 1
	if w < 20 {
		w = 20
	}
	return w
}

// View implements tea.Model.
func (m *Model) View() string {
	switch m.screen {
	case screenEnv:
		return m.viewEnv()
	case screenApps:
		return m.viewApps()
	case screenOpts:
		return m.viewOpts()
	case screenConfirm:
		return m.viewConfirm()
	case screenInstall:
		return m.viewInstall()
	}
	return ""
}

func (m *Model) header(sub string) string {
	w := m.width - 1
	if w < 10 {
		w = 10
	}
	if w > 110 {
		w = 110
	}
	line1 := titleStyle.Render("Установщик приложений") + dimStyle.Render("  ·  "+sub)
	sep := dimStyle.Render(strings.Repeat("─", w))
	return line1 + "\n" + sep + "\n\n"
}

func (m *Model) viewEnv() string {
	var b strings.Builder
	b.WriteString(m.header("Шаг 1 из 4 · Окружение"))
	b.WriteString("Выбери окружение рабочего стола и нажми Enter.\n")
	b.WriteString("Ничего не выбирать тоже можно — тогда установятся только приложения.\n\n")
	for i, env := range catalog.Environments {
		cursor := "  "
		if i == m.envCursor {
			cursor = cursorStyle.Render("❯ ")
		}
		box := uncheckedStyle.Render("[ ]")
		if m.envChecked[i] {
			box = checkedStyle.Render("[x]")
		}
		name := env.Name
		if i == m.envCursor {
			name = cursorStyle.Render(name)
		}
		b.WriteString(cursor + box + " " + name + "\n")
		b.WriteString("      " + dimStyle.Render(env.Description) + "\n")
	}
	b.WriteString("\n")
	b.WriteString(dimStyle.Render("Автоматически при установке Cinnamon:") + "\n")
	b.WriteString("  • " + dimStyle.Render("верхняя панель 40px с твоими апплетами") + "\n")
	b.WriteString("  • " + dimStyle.Render("тема Adwaita-dark, иконки Papirus-Dark, курсор Adwaita") + "\n")
	b.WriteString("  • " + dimStyle.Render("освобождение Alt+Space под Albert (если выбран Albert)") + "\n\n")
	if m.statusMsg != "" {
		for _, l := range wrapLine(m.statusMsg, m.contentWidth()) {
			b.WriteString(warnStyle.Render(l) + "\n")
		}
		b.WriteString("\n")
	}
	b.WriteString(dimStyle.Render("↑/↓ — выбор · Tab — отметить · Enter — далее · Ctrl+C — выход"))
	return b.String()
}

func (m *Model) viewApps() string {
	var b strings.Builder
	b.WriteString(m.header("Шаг 2 из 4 · Приложения"))
	b.WriteString("Отметь приложения, которые нужно установить (Tab — вкл/выкл), затем Enter.\n\n")

	total := len(catalog.Apps)
	visible := m.height - 10
	if visible < 3 {
		visible = 3
	}
	start, end := listWindow(m.appCursor, total, visible)
	selected := 0
	for _, ok := range m.appChecked {
		if ok {
			selected++
		}
	}
	if start > 0 {
		b.WriteString(dimStyle.Render(fmt.Sprintf("  … выше ещё %d", start)) + "\n")
	}
	for i := start; i < end; i++ {
		app := catalog.Apps[i]
		cursor := "  "
		if i == m.appCursor {
			cursor = cursorStyle.Render("❯ ")
		}
		box := uncheckedStyle.Render("[ ]")
		if m.appChecked[i] {
			box = checkedStyle.Render("[x]")
		}
		name := padRight(app.Name, 13)
		if i == m.appCursor {
			name = cursorStyle.Render(name)
		}
		pkg := dimStyle.Render(padRight(app.Package, 16))
		src := dimStyle.Render(padRight(string(app.Source), 4))
		if app.Source == catalog.AUR {
			src = warnStyle.Render(padRight(string(app.Source), 4))
		}
		b.WriteString(cursor + box + " " + name + " " + pkg + " " + src + "\n")
	}
	if end < total {
		b.WriteString(dimStyle.Render(fmt.Sprintf("  … ниже ещё %d", total-end)) + "\n")
	}
	b.WriteString("\n")
	b.WriteString(dimStyle.Render(fmt.Sprintf("Выбрано: %d из %d", selected, total)) + "\n")
	b.WriteString(dimStyle.Render("↑/↓ — выбор · Tab — вкл/выкл · Enter — далее · Esc — назад · Ctrl+C — выход"))
	return b.String()
}

func (m *Model) viewOpts() string {
	var b strings.Builder
	b.WriteString(m.header("Шаг 3 из 4 · Параметры"))
	b.WriteString("Tab — включить/выключить, Enter — к подтверждению.\n\n")

	total := len(m.optItems)
	visible := (m.height - 14) / 2
	if visible < 1 {
		visible = 1
	}
	start, end := listWindow(m.optCursor, total, visible)
	if start > 0 {
		b.WriteString(dimStyle.Render(fmt.Sprintf("  … выше ещё %d", start)) + "\n")
	}
	for i := start; i < end; i++ {
		it := m.optItems[i]
		cursor := "  "
		if i == m.optCursor {
			cursor = cursorStyle.Render("❯ ")
		}
		box := uncheckedStyle.Render("[ ]")
		if it.Value {
			box = checkedStyle.Render("[x]")
		}
		title := it.Title
		if i == m.optCursor {
			title = cursorStyle.Render(title)
		}
		b.WriteString(cursor + box + " " + title + "\n")
		b.WriteString("      " + dimStyle.Render(it.Desc) + "\n")
	}
	if end < total {
		b.WriteString(dimStyle.Render(fmt.Sprintf("  … ниже ещё %d", total-end)) + "\n")
	}
	if total == 0 {
		b.WriteString(dimStyle.Render("Дополнительных настроек для выбранного набора нет — нажми Enter.") + "\n")
	}
	b.WriteString("\n")
	if m.statusMsg != "" {
		for _, l := range wrapLine(m.statusMsg, m.contentWidth()) {
			b.WriteString(errStyle.Render(l) + "\n")
		}
		b.WriteString("\n")
	}
	var auto []string
	if m.hasEnv("cinnamon") {
		auto = append(auto, "панель Cinnamon 40px, тема Adwaita-dark, иконки Papirus-Dark, апплеты")
		if m.hasApp("albert") {
			auto = append(auto, "освободить Alt+Space под Albert")
		}
	}
	if len(auto) > 0 {
		b.WriteString(dimStyle.Render("Автоматически (без тумблера):") + "\n")
		for _, l := range auto {
			b.WriteString("  • " + dimStyle.Render(l) + "\n")
		}
	}
	b.WriteString("\n")
	b.WriteString(dimStyle.Render("↑/↓ — выбор · Tab — вкл/выкл · Enter — далее · Esc — назад · Ctrl+C — выход"))
	return b.String()
}

func (m *Model) confirmStatusLines() []string {
	if m.statusMsg == "" {
		return nil
	}
	return wrapLine(m.statusMsg, m.contentWidth())
}

// confirmPageSize is how many wrapped summary lines fit on the confirm screen.
func (m *Model) confirmPageSize() int {
	h := m.height - 5 // header(3) + blank before footer(1) + footer(1)
	if s := m.confirmStatusLines(); len(s) > 0 {
		h -= len(s) + 1
	}
	if h < 2 {
		h = 2
	}
	return h
}

func (m *Model) summaryLines() []string {
	plan := m.plan
	if plan == nil {
		return []string{"План не сформирован."}
	}
	var envs []string
	for _, e := range catalog.Environments {
		if plan.Selection.HasEnv(e.ID) {
			envs = append(envs, e.Name)
		}
	}
	env := strings.Join(envs, ", ")
	if env == "" {
		env = "—"
	}
	repoPkgs := strings.Join(plan.RepoPackages, ", ")
	if repoPkgs == "" {
		repoPkgs = "—"
	}
	lines := []string{
		"Окружение: " + env,
		"",
		"Пакеты (репозиторий): " + repoPkgs,
		"",
	}
	if len(plan.AURPackages) > 0 {
		lines = append(lines, "Пакеты (AUR): "+strings.Join(plan.AURPackages, ", "))
	} else {
		lines = append(lines, "Пакеты (AUR): —")
	}
	lines = append(lines, "", "Действия с конфигами:")
	if len(plan.Actions) == 0 {
		lines = append(lines, "  • нет")
	}
	for _, a := range plan.Actions {
		lines = append(lines, "  • "+a)
	}
	if plan.BackupDir != "" {
		lines = append(lines, "", "Резервная копия: "+plan.BackupDir)
	}
	if m.dryRun {
		lines = append(lines, "", "Режим --dry-run: шаги и команды будут показаны, но ничего не установится и не запишется.")
	}
	if m.sudoBusy {
		lines = append(lines, "", "Запрашиваю права sudo…")
	}
	return lines
}

func (m *Model) summaryWrapped() []string {
	var out []string
	w := m.contentWidth()
	for _, l := range m.summaryLines() {
		out = append(out, wrapLine(l, w)...)
	}
	return out
}

func (m *Model) summaryMaxScroll() int {
	max := len(m.summaryWrapped()) - m.confirmPageSize()
	if max < 0 {
		return 0
	}
	return max
}

func (m *Model) viewConfirm() string {
	var b strings.Builder
	b.WriteString(m.header("Шаг 4 из 4 · Подтверждение"))
	if m.statusMsg != "" {
		for _, l := range m.confirmStatusLines() {
			b.WriteString(errStyle.Render(l) + "\n")
		}
		b.WriteString("\n")
	}
	lines := m.summaryWrapped()
	page := m.confirmPageSize()
	maxScroll := len(lines) - page
	if maxScroll < 0 {
		maxScroll = 0
	}
	off := m.confirmScroll
	if off > maxScroll {
		off = maxScroll
	}
	if off < 0 {
		off = 0
	}
	end := off + page
	if end > len(lines) {
		end = len(lines)
	}
	for _, l := range lines[off:end] {
		b.WriteString(l + "\n")
	}
	b.WriteString("\n")
	hint := "Enter — установить · Esc — назад · ↑/↓ — прокрутка · Ctrl+C — выход"
	if m.dryRun {
		hint = "Enter — запустить dry-run · Esc — назад · ↑/↓ — прокрутка · Ctrl+C — выход"
	}
	if maxScroll > 0 {
		hint += fmt.Sprintf("  [%d/%d]", off, maxScroll)
	}
	b.WriteString(dimStyle.Render(hint))
	return b.String()
}

func (m *Model) installFailedCount() int {
	n := 0
	for _, st := range m.stepStatuses {
		if st == statusFailed {
			n++
		}
	}
	return n
}

func (m *Model) installStatusLines() []string {
	w := m.contentWidth()
	var raw []string
	if m.installErr != nil {
		raw = append(raw, "✗ Установка прервана: "+m.installErr.Error())
	} else if m.dryRun {
		raw = append(raw, "✓ Dry-run завершён: команды не выполнялись, файлы не изменялись.")
	} else {
		configured := m.plan != nil && len(m.plan.Actions) > 0
		if configured {
			raw = append(raw, "✓ Готово! Всё установлено и настроено.")
		} else {
			raw = append(raw, "✓ Готово! Всё установлено.")
		}
		if m.plan != nil && m.plan.Selection.HasEnv("cinnamon") {
			relogin := "Перезайди в сеанс Cinnamon (выйти и войти), чтобы применились панель и апплеты."
			if m.plan.Selection.PlankConfig && m.plan.Selection.HasApp("plank") {
				relogin = "Перезайди в сеанс Cinnamon (выйти и войти), чтобы применились панель, апплеты и док."
			}
			raw = append(raw, relogin)
		}
	}
	if m.plan != nil && m.plan.BackupDir != "" {
		if _, err := os.Stat(m.plan.BackupDir); err == nil {
			raw = append(raw, "Резервная копия: "+m.plan.BackupDir)
		}
	}
	if m.logPath != "" {
		raw = append(raw, "Журнал: "+m.logPath)
	}
	var out []string
	for _, l := range raw {
		out = append(out, wrapLine(l, w)...)
	}
	return out
}

// installLogHeight is the number of log lines visible on the progress screen.
func (m *Model) installLogHeight() int {
	var fixed int
	if m.finished {
		fixed = 9 + m.installFailedCount() + len(m.installStatusLines())
	} else {
		fixed = 8 + len(m.stepTitles)
	}
	h := m.height - fixed
	if h < 2 {
		h = 2
	}
	return h
}

func (m *Model) logMaxOffset() int {
	max := len(m.logLines) - m.installLogHeight()
	if max < 0 {
		return 0
	}
	return max
}

func (m *Model) viewInstall() string {
	var b strings.Builder
	sub := "Установка"
	if m.finished {
		switch {
		case m.installErr != nil:
			sub = "Установка прервана"
		case m.dryRun:
			sub = "Dry-run завершён"
		default:
			sub = "Готово"
		}
	}
	b.WriteString(m.header(sub))

	if m.finished {
		done, failed := 0, 0
		var failedTitles []string
		for i, st := range m.stepStatuses {
			switch st {
			case statusDone:
				done++
			case statusFailed:
				failed++
				failedTitles = append(failedTitles, m.stepTitles[i])
			}
		}
		line := "Шаги: " + stepDoneStyle.Render(fmt.Sprintf("✓ %d из %d", done, len(m.stepStatuses)))
		if failed > 0 {
			line += " · " + stepFailStyle.Render(fmt.Sprintf("✗ %d", failed))
		}
		b.WriteString(line + "\n")
		for _, t := range failedTitles {
			b.WriteString(stepFailStyle.Render("  ✗ "+t) + "\n")
		}
	} else {
		b.WriteString(dimStyle.Render("Шаги:") + "\n")
		for i, title := range m.stepTitles {
			var mark, text string
			switch m.stepStatuses[i] {
			case statusDone:
				mark = stepDoneStyle.Render("✓")
				text = title
			case statusRunning:
				mark = runStyle.Render("▶")
				text = runStyle.Render(title)
			case statusFailed:
				mark = stepFailStyle.Render("✗")
				text = stepFailStyle.Render(title)
			default:
				mark = stepPendStyle.Render("○")
				text = stepPendStyle.Render(title)
			}
			b.WriteString("  " + mark + " " + text + "\n")
		}
	}

	b.WriteString("\n")
	b.WriteString(dimStyle.Render("Журнал:") + "\n")
	win := tailWindow(m.logLines, m.installLogHeight(), m.logOffset)
	for _, l := range win {
		if strings.HasPrefix(l, "$ ") || strings.HasPrefix(l, "[dry-run]") {
			b.WriteString(dimStyle.Render(l) + "\n")
		} else {
			b.WriteString(l + "\n")
		}
	}
	if len(win) == 0 {
		b.WriteString(dimStyle.Render("  (пока пусто)") + "\n")
	}
	b.WriteString("\n")

	if m.finished {
		for i, l := range m.installStatusLines() {
			switch {
			case i == 0 && m.installErr != nil:
				b.WriteString(errStyle.Render(l) + "\n")
			case i == 0:
				b.WriteString(okStyle.Render(l) + "\n")
			default:
				b.WriteString(dimStyle.Render(l) + "\n")
			}
		}
		b.WriteString("\n")
	}

	hint := "Ctrl+C — отменить установку · PgUp/PgDn, ↑/↓ — прокрутка журнала"
	if m.finished {
		hint = "Enter / q — выход · PgUp/PgDn, ↑/↓ — прокрутка журнала"
	}
	b.WriteString(dimStyle.Render(hint))
	return b.String()
}
