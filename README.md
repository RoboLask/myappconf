# myappconf

Небольшой TUI-установщик для Arch Linux / EndeavourOS: ставит нужные пакеты и раскладывает мои конфиги Cinnamon, Albert и Plank.

Собирается в один бинарник. Управление — стрелки, `Tab`, `Enter`, `Esc`.

## Что умеет

- **Окружение (опционально).** На первом шаге можно выбрать Cinnamon или вообще ничего не выбирать. Если Cinnamon не выбран — ставятся только приложения, без панели/тем/хоткеев Cinnamon.
- **Приложения.** Список с галочками, по умолчанию выбрано всё. Можно убрать лишнее.
- **Конфиги (по ситуации).** Показываются только нужные пункты:
  - конфиг Albert (`Alt+Space`);
  - конфиг Plank (лаунчеры только выбранных приложений, тема `Transparent`);
  - автозапуск Albert / Plank;
  - хоткеи Super+ для Cinnamon (`Super+W` — Firefox, `Super+Q` — Velocitty, `Super+C` — закрыть окно).
- **Cinnamon-настройки (только если выбран Cinnamon).** Панель сверху 40px, апплеты, тема `Adwaita-dark`, иконки `Papirus-Dark`, курсор `Adwaita`, освобождение `Alt+Space` под Albert. Обои и раскладку не трогает.
- **Безопасность.** Перед изменением конфигов делает бэкап, пишет лог, умеет `--dry-run`. Уже установленные пакеты не переустанавливаются (`--needed`).

## Быстрый старт

```bash
git clone <URL_РЕПОЗИТОРИЯ>
cd myappconf

make build
./myappconf --dry-run   # посмотреть, что будет сделано (ничего не меняет)
./myappconf             # реальная установка
```

Нужны: Arch-совместимая система (`pacman`), обычный пользователь (не root), интернет для пакетов. `sudo` попросит пароль один раз в начале установки. Для `dconf` запускай из обычной графической сессии.

Если `yay` не установлен — установщик поставит его сам. Для Steam при необходимости включит `[multilib]`.

## Как добавить свою программу

Список приложений лежит в одном файле: [`internal/catalog/apps.txt`](internal/catalog/apps.txt).

Формат строки:

```text
id | Название | пакет | источник | лаунчер Plank | закрепление на панели
```

| Поле | Обязательно | Пример | Что значит |
|---|---:|---|---|
| `id` | да | `telegram` | короткий ID (латиница/цифры/`-`/`_`) |
| Название | да | `Telegram` | как видно в меню установщика |
| пакет | да | `telegram-desktop` | пакет pacman/AUR |
| источник | да | `repo` или `AUR` | откуда ставить |
| лаунчер Plank | нет | `telegram.dockitem` | файл из `assets/plank/launchers/` |
| закрепление на панели | нет | `telegram.desktop` | `.desktop` для панели Cinnamon |

Примеры:

```text
# обычная программа из репозитория
telegram | Telegram | telegram-desktop | repo

# программа из AUR
mytool | My Tool | mytool-bin | AUR

# с иконкой в Plank и закреплением на панели Cinnamon
firefox | Firefox | firefox | repo | firefox-2.dockitem | firefox.desktop
```

Чтобы убрать программу — удали строку или закомментируй её через `#`.
Порядок строк = порядок в установщике, в Plank и на панели.

После правки пересобери:

```bash
make build
```

## Команды

```bash
make build    # собрать ./myappconf
make dry-run  # собрать и запустить в dry-run
make run      # собрать и запустить
make check    # gofmt + vet + test
make clean    # удалить бинарник
```

## Где что лежит

```text
internal/catalog/apps.txt   список приложений (главный файл для правок)
internal/catalog/           разбор списка и описание окружений/пакетов
internal/installer/         план установки, бэкап, pacman/yay, dconf, конфиги
internal/tui/               интерфейс (Bubble Tea)
assets/                     встроенные конфиги (Cinnamon/Albert/Plank/autostart)
```

## Бэкапы и логи

- Бэкап: `~/.local/state/myappconf/backups/<дата-время>/` (только то, что реально меняется).
- Лог: `~/.local/state/myappconf/logs/install-<дата-время>.log`.
- Бэкап создаётся только когда есть изменения конфигов. Для установки одних пакетов бэкап не нужен.

Ручной откат конфигов Cinnamon/Plank:

```bash
cp -a ~/.local/state/myappconf/backups/<timestamp>/.config/. ~/.config/
dconf load /org/cinnamon/ < ~/.local/state/myappconf/backups/<timestamp>/cinnamon.dconf
dconf load /net/launchpad/plank/ < ~/.local/state/myappconf/backups/<timestamp>/plank.dconf
```

После применения панели/апплетов/дока нужно выйти из сеанса Cinnamon и зайти снова.

## Лицензия

[MIT](LICENSE)
