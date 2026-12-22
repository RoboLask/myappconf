// my_app_installer installs a personal set of applications and desktop
// configuration on Arch Linux / EndeavourOS (Cinnamon) through a TUI.
package main

import (
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"my_app_installer/internal/installer"
	"my_app_installer/internal/tui"
)

// version can be overridden at build time:
//
//	go build -ldflags "-X main.version=1.2.3"
var version = "0.1.0"

func main() {
	dryRun := flag.Bool("dry-run", false, "пройти все шаги, показывая команды, но ничего не выполнять")
	showVersion := flag.Bool("version", false, "показать версию и выйти")
	flag.Usage = func() {
		out := flag.CommandLine.Output()
		fmt.Fprintf(out, "Установщик приложений и конфигов для Arch Linux / EndeavourOS (Cinnamon).\n\n")
		fmt.Fprintf(out, "Использование: %s [--dry-run] [--version]\n\n", os.Args[0])
		flag.PrintDefaults()
	}
	flag.Parse()

	if *showVersion {
		fmt.Println("my_app_installer", version)
		return
	}
	if err := installer.CheckHost(); err != nil {
		fmt.Fprintln(os.Stderr, "Ошибка:", err)
		os.Exit(1)
	}
	if err := installer.CheckUser(); err != nil {
		fmt.Fprintln(os.Stderr, "Ошибка:", err)
		os.Exit(1)
	}

	m := tui.New(*dryRun)
	p := tea.NewProgram(m, tea.WithAltScreen())
	final, err := p.Run()
	if fm, ok := final.(*tui.Model); ok {
		fm.Close()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "Ошибка TUI:", err)
		os.Exit(1)
	}
}
