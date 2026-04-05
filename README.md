# Агент размещения приманок

Консольный агент на Go для размещения honeytoken-приманок, хранения их метаданных в SQLite и проверки факта срабатывания.

## Что умеет

- размещает файловые приманки
- размещает mock-приманки для registry на Linux
- размещает marker-файлы, имитирующие сохраненные browser credentials
- проверяет удаление, изменение и чтение приманок
- пишет события срабатывания в формате JSON Lines
- выводит список всех размещенных приманок в виде таблицы

## Структура проекта

```text
.
├── cmd/agent/main.go
├── internal/cli
├── internal/config
├── internal/honeytoken
├── internal/logger
├── internal/model
├── internal/service
├── internal/storage
├── Dockerfile
├── Makefile
├── README.md
├── go.mod
└── .gitignore
```

## Требования

- Go 1.25+
- C toolchain для сборки `github.com/mattn/go-sqlite3`, так как драйвер использует CGO

## Конфигурация

По умолчанию используются следующие пути:

- SQLite-база: `var/lib/honeypot/honeytokens.db`
- директория mock registry: `var/mock-registry`
- директория browser markers: `var/browser-credentials`
- лог активаций: `/var/log/honeypot/activations.log`

При необходимости их можно переопределить через переменные окружения:

- `HONEYPOT_DB_PATH`
- `HONEYPOT_LOG_PATH`
- `HONEYPOT_REGISTRY_DIR`
- `HONEYPOT_BROWSER_DIR`

Для локального запуска без `root` обычно удобнее переопределить путь к логам:

```bash
export HONEYPOT_LOG_PATH=./var/log/honeypot/activations.log
```

## Сборка

```bash
go mod tidy
go build -o agent ./cmd/agent
```

или через `Makefile`:

```bash
make build
```

## Использование

### Разместить файловую приманку

```bash
./agent place --type=file --path=/tmp/secret.txt --content="password=supersecret123"
```

### Разместить mock registry credential

```bash
./agent place --type=credential --target=registry --name=HoneyUser --password=fakePass
```

На Linux вместо записи в реестр создается marker-файл в директории mock registry.

### Разместить browser credential marker

```bash
./agent place --type=credential --target=browser --url=example.com --login=honey
```

### Вывести список приманок

```bash
./agent list
```

### Проверить срабатывания

```bash
./agent check
```

## Как работает проверка

### File

- если файл отсутствует, фиксируется `deleted`
- если изменился hash или `mtime`, фиксируется `modified`

### Registry mock

- если marker-файл отсутствует, фиксируется `deleted`
- если изменилось содержимое или `mtime`, фиксируется `modified`

### Browser credential

- если обновился `atime`, фиксируется `read`
- если marker-файл удален, фиксируется `deleted`

После срабатывания приманка получает статус `compromised`, а событие записывается в лог.

Важно: определение чтения через `atime` зависит от настроек файловой системы. На Linux при `relatime` или `noatime` время доступа может обновляться не при каждом чтении.

## Пример записи в логе

```json
{"timestamp":"2026-04-01T10:00:00Z","type":"file","name":"secret.txt","action":"modified","status":"compromised"}
```

## Docker

Для изолированной сборки и запуска можно использовать Docker:

```bash
docker build -t honeytoken-agent .
```

Пример запуска:

```bash
docker run --rm \
  -e HONEYPOT_LOG_PATH=/workspace/var/log/honeypot/activations.log \
  -v "$(pwd)/var:/workspace/var" \
  honeytoken-agent list
```

Если агент в контейнере должен работать с файлами хоста, нужно использовать bind mount.

## Примечания

- реализация ориентирована в первую очередь на Linux
- поддержку реального Windows registry при необходимости можно вынести в отдельную реализацию через build tags
- SQLite-база создается автоматически при первом запуске
