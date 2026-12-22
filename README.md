# my_app_installer

TUI-установщик личного набора приложений и конфигов для **Arch Linux / EndeavourOS** с **Cinnamon**.
Написан на Go (Bubble Tea + Lip Gloss), собирается в один бинарник со вшитыми конфигами.

## Что делает

Мастер из четырёх шагов:

1. **Окружение** — `Tab` отметить, `Enter` подтвердить. Сейчас доступен Cinnamon. **Можно ничего не выбирать**: нажми `Enter` без отметки — тогда установятся только выбранные приложения, а пакеты и настройки Cinnamon применяться не будут.
2. **Приложения** — мультивыбор (все отмечены по умолчанию), `↑/↓` — перемещение, `Tab` — вкл/выкл, `Enter` — далее, `Esc` — назад.
3. **Параметры** — тумблеры, зависящие от выбранного набора:
   - **Конфиг Plank** — если выбран Plank: лаунчеры только выбранных приложений + тема дока `Transparent`;
   - **Конфиг Albert** — если выбран Albert: настройки окна и `hotkey=Alt+Space`;
   - **Автозапуск** — если выбран Albert и/или Plank: `.desktop`-файлы в `~/.config/autostart`;
   - **Хоткеи Super+** — только если выбрано окружение Cinnamon: `Super+W → firefox`, `Super+Q → velocitty`, `Super+C` — закрыть окно.
4. **Подтверждение** — сводка пакетов и действий, затем установка с журналом и шагами.

Если выбран Cinnamon, дополнительно и всегда (без тумблера) применяются:

- верхняя панель 40px с твоим набором апплетов и их настройками;
- тема Cinnamon `cinnamon`, GTK `Adwaita-dark`, иконки `Papirus-Dark`, курсор `Adwaita`;
- освобождение `Alt+Space` (очистка `activate-window-menu` в Cinnamon), если выбран Albert.

Обои и раскладка клавиатуры не трогаются.

## Запуск

```bash
make build                    # собрать ./my_app_installer
./my_app_installer            # обычная установка (sudo спросит пароль один раз при старте установки)
./my_app_installer --dry-run  # показать шаги и команды, ничего не меняя
./my_app_installer --version
```

Без `make`:

```bash
go build -o my_app_installer .
go test ./...
```

Требования:

- Arch-совместимая система (`pacman`, `ID_LIKE=arch`), на чистой системе — интернет и включённые `core`/`extra`/`multilib`;
- запуск **от обычного пользователя** (`yay`/`makepkg` не работают от root);
- для `dconf`/`gsettings` нужна активная сессия D-Bus (обычный терминал внутри Cinnamon подходит);
- для сборки: Go 1.24+; для запуска собранного бинарника Go не нужен.

`yay` ставится автоматически, если его нет: из репозитория (EndeavourOS) или сборкой `yay-bin` из AUR (`git` + `base-devel` + `makepkg`). Для Steam при необходимости включается `[multilib]` в `/etc/pacman.conf`.

## Как добавить или убрать программу

Список приложений — обычный текстовый файл [`internal/catalog/apps.txt`](internal/catalog/apps.txt). Код менять не нужно.

Формат строки (поля разделены `|`):

```
id | Название | пакет | источник | лаунчер Plank | закрепление на панели
```

- `id` — короткий уникальный идентификатор (латиница, цифры, `-`, `_`);
- `Название` — как программа называется в установщике;
- `пакет` — имя пакета pacman или AUR;
- `источник` — `repo` (официальные репозитории) или `AUR`;
- `лаунчер Plank` — необязательно: имя файла из `assets/plank/launchers/` (сам `.dockitem` тоже нужно туда положить);
- `закрепление на панели` — необязательно: `.desktop`-файл для закрепления на панели Cinnamon.

Примеры:

```
# новая программа из репозитория
telegram | Telegram | telegram-desktop | repo

# новая программа из AUR
mytool | My Tool | mytool-bin | AUR

# с лаунчером Plank и закреплением на панели Cinnamon
firefox | Firefox | firefox | repo | firefox-2.dockitem | firefox.desktop
```

Пустые строки и строки, начинающиеся с `#`, игнорируются. Порядок строк задаёт порядок в списке установщика, в доке Plank и на панели Cinnamon. Чтобы убрать программу — удали или закомментируй строку. После правки пересобери: `make build`. Ошибки в файле (опечатка в источнике, дубликат id или пакета, нехватка полей) сразу видны в `go test ./...`, а при запуске программа сообщит о них и не стартует.

Сейчас в списке по умолчанию: Firefox, Velocitty, RSCode, SolidCraft, Obsidian, PhotoCraft, mpv, Steam, WordCraft, qBittorrent, Albert, Plank.

Базовый набор Cinnamon (ставится только при выбранном Cinnamon): `cinnamon`, `cinnamon-control-center`, `cinnamon-screensaver`, `cinnamon-session`, `cinnamon-settings-daemon`, `cinnamon-translations`, `nemo`, `dconf`, `gnome-themes-extra`, `papirus-icon-theme`.

## Что где лежит

- `internal/catalog/apps.txt` — список приложений (одна строка = одна программа).
- `internal/catalog/` — разбор списка, окружения и базовые пакеты Cinnamon.
- `assets/` — снимок конфигов, вшивается в бинарник через `go:embed`:
  - `cinnamon/panel.dconf` — выбранные ключи панели/темы (`/org/cinnamon/`);
  - `cinnamon/keybindings-super.dconf` — пользовательские `Super+`-хоткеи;
  - `cinnamon/spices/` — настройки апплетов панели; в `grouped-window-list` список закреплённых приложений фильтруется по выбранным приложениям;
  - `albert/config`, `plank/launchers/*.dockitem`, `autostart/*.desktop`.
- `internal/installer` — построение плана, выполнение шагов, бэкап, правка `pacman.conf`, dconf, работа с `yay`.
- `internal/tui` — модель и экраны Bubble Tea.
- `Makefile` — `build`, `run`, `dry-run`, `test`, `vet`, `fmt`, `check`, `clean`.

## Бэкап, журнал, откат

- Резервная копия перед изменениями: `~/.local/state/my_app_installer/backups/<YYYYMMDD-HHMMSS>/`
  - файлы лежат с путями относительно `$HOME` (например, `.config/albert/config`);
  - дампы dconf: `cinnamon.dconf` (`/org/cinnamon/`) и `plank.dconf` (`/net/launchpad/plank/`);
  - копируется только то, что будет изменено; если меняются только пакеты, бэкап не создаётся.
- Журнал установки: `~/.local/state/my_app_installer/logs/install-<YYYYMMDD-HHMMSS>.log`.

Ручной откат (для выбранного Cinnamon):

```bash
cp -a ~/.local/state/my_app_installer/backups/<timestamp>/.config/. ~/.config/
dconf load /org/cinnamon/ < ~/.local/state/my_app_installer/backups/<timestamp>/cinnamon.dconf
dconf load /net/launchpad/plank/ < ~/.local/state/my_app_installer/backups/<timestamp>/plank.dconf
```

После применения панели, апплетов и дока нужно перезайти в сеанс Cinnamon (выйти и войти).

## Проверка

```bash
make check   # gofmt + go vet + go test
```

Тесты покрывают разбор `apps.txt`, план установки с окружением и без него, фильтрацию приложений и лаунчеров Plank, патч `pinned-apps`, включение `multilib`, бэкап, dry-run, обработку ошибок/отмены и логику TUI.

## Лицензия

MIT — см. [LICENSE](LICENSE).
