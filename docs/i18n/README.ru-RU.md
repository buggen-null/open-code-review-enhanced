> В совместной проверке нескольких проектов теперь видны цепочки вызовов и авторы изменений из исходных репозиториев. В веб-интерфейсе можно переключать модели, обновлять ключи и настраивать общие репозитории. [`2.1.5-upstream.1.14.14`](../release-notes-2.1.5-upstream.1.14.14.md) · `npm install -g open-code-review-enhanced@upstream`
>
> В версии `upstream` отправьте ветки `feature/order` и `main` в каждый репозиторий и один раз укажите их на странице `/submit`. Один проект запускает обычное ревью, несколько проектов проверяются в общей сессии.

# Open Code Review Enhanced · Расширенная версия

**AI CLI для ревью кода с китайским интерфейсом, управлением задачами в браузере и отслеживанием результатов.**

`open-code-review-enhanced` — независимо поддерживаемый форк [Alibaba Open Code Review](https://github.com/alibaba/open-code-review). Команда после установки — `ocr`. Проверка Git diff, сканирование целых файлов, настройка моделей и запись сессий унаследованы от исходного проекта.

[![npm](https://img.shields.io/npm/v/open-code-review-enhanced?label=npm&color=2563eb)](https://www.npmjs.com/package/open-code-review-enhanced)
[![License: Apache-2.0](https://img.shields.io/badge/License-Apache--2.0-blue.svg)](https://github.com/buggen-null/open-code-review-enhanced/blob/v2.1.1/LICENSE)

[简体中文](https://github.com/buggen-null/open-code-review-enhanced/blob/v2.1.1/README.md) · [日本語](https://github.com/buggen-null/open-code-review-enhanced/blob/v2.1.1/docs/i18n/README.ja-JP.md) · [한국어](https://github.com/buggen-null/open-code-review-enhanced/blob/v2.1.1/docs/i18n/README.ko-KR.md) · [Русский](https://github.com/buggen-null/open-code-review-enhanced/blob/v2.1.1/docs/i18n/README.ru-RU.md)

## Что расширено и улучшено

Не все базовые возможности в этой таблице созданы с нуля в данном форке.

| Область | Изменения |
| --- | --- |
| Китайский интерфейс | Переключение китайского и английского в просмотрщике, китайское руководство CLI и необязательный китайский шаблон контекста ревью. |
| Запуск из браузера | URL репозитория, каталог, ветки, автор заявки и дополнительный промпт. Поддержка внутренних HTTP Git URL и клонирования в дочерний каталог. |
| Управление задачами | Очередь, выполнение, завершение, ошибка и отмена; прогресс, длительность и причина ошибки. Отмена, удаление и повторная отправка с заполненными исходными данными. |
| Связь с результатами | Переход от задачи к её сессии, исправление ошибочной привязки к старой сессии, очистка связанных задач при удалении сессии или репозитория. |
| Работа с замечаниями | Фильтры и счётчики для существующих отметок «исправлено» и «игнорировать», сочетание с важностью, типом и поиском; просмотр и копирование полного пути. |
| Сравнение сессий | Новые, сохраняющиеся, исчезнувшие и не проверенные повторно замечания; приоритет обработки по важности и типу. |
| Отчёты | Экспорт Markdown в дополнение к HTML: сведения о сессии, позиции замечаний и фрагменты кода. |
| Авторство Git | Улучшены определение автора и обработка недоступных данных Git; удаляются дублирующие строки авторства и заголовки с номерами от модели. |
| Развёртывание и стабильность | Исправлены ссылки, действия и прогресс за Nginx с префиксом пути; улучшены загрузка крупных списков, длинные строки и сообщения об ошибках проверки больших файлов. |

«Исчезнувшее» означает, что замечание не обнаружено в текущем ревью; исправление требует подтверждения человеком. Ошибка повторной проверки файла не означает, что он исправлен. Отметки хранятся в браузере. Фильтры и отметки не исключают замечания из экспортируемого отчёта.

## Установка и настройка

Требуются Node.js ≥ 14 и Git ≥ 2.41. Доступны пакеты для Windows, macOS и Linux на x64／ARM64.

```bash
npm install -g open-code-review-enhanced@latest
ocr --version
ocr config provider
ocr config model
ocr llm test
```

Настройте провайдера, API key и модель. Если другой глобальный пакет предоставляет команду `ocr`, устраните конфликт. Стабильная версия в `latest` — `2.1.1`; тестовый канал `test` ведётся отдельно.

### macOS（Терминал）

Поддерживаются Apple Silicon（ARM64）и Intel（x64）. npm выбирает бинарный пакет по архитектуре запущенного Node.js. Установите [Node.js LTS](https://nodejs.org/en/download)（включает npm）и [Git](https://git-scm.com/downloads/mac). Если Homebrew уже установлен:

```bash
brew install node git
```

Откройте терминал заново, проверьте окружение, установите пакет и запустите просмотрщик:

```bash
node --version
npm --version
git --version
npm install -g open-code-review-enhanced@latest
ocr --version
ocr viewer --addr 127.0.0.1:5483
```

Для обновления повторите `npm install -g open-code-review-enhanced@latest`. При `EACCES` используйте установку Node.js для пользователя или доступный для записи глобальный каталог npm. См. [инструкцию npm по правам доступа](https://docs.npmjs.com/resolving-eacces-permissions-errors-when-installing-packages-globally/).

### Windows（PowerShell）

Поддерживаются x64 и ARM64; выбор зависит от архитектуры Node.js. Установите [Node.js LTS](https://nodejs.org/en/download) и [Git for Windows](https://git-scm.com/downloads/win). При наличии WinGet:

```powershell
winget install --id OpenJS.NodeJS.LTS --exact --source winget
winget install --id Git.Git --exact --source winget
```

Закройте и снова откройте PowerShell, затем выполните:

```powershell
node --version
npm.cmd --version
git --version
npm.cmd install -g open-code-review-enhanced@latest
ocr.cmd --version
ocr.cmd viewer --addr 127.0.0.1:5483
```

Для обновления повторите `npm.cmd install -g open-code-review-enhanced@latest`. Использование `npm.cmd`／`ocr.cmd` позволяет избежать блокировки `npm.ps1`／`ocr.ps1` политикой PowerShell без изменения этой политики. Далее команды `ocr` можно писать как `ocr.cmd`. Если команда не найдена, откройте терминал заново и убедитесь, что глобальный каталог из `npm.cmd config get prefix` включён в пользовательский `PATH`.

### Linux

После установки Node.js и Git выполните:

```bash
npm install -g open-code-review-enhanced@latest
ocr --version
```

На любой платформе откройте [http://127.0.0.1:5483](http://127.0.0.1:5483). Перед новым AI-ревью настройте модель.

## Ревью и веб-интерфейс

Запускайте команды в Git-репозитории. Подставьте реальные имена веток, пути и ID сессий.

```bash
ocr review --preview
ocr review
ocr review --default-prompt --background "Check authentication and error handling"
ocr review --from main --to feature-branch
ocr scan --path src
ocr viewer --addr 127.0.0.1:5483
```

Откройте [http://127.0.0.1:5483](http://127.0.0.1:5483) для создания задач и просмотра прогресса и результатов. Китайский шаблон контекста включается явно через `--default-prompt`. Можно также получить путь через `ocr background-path` и передать его в `--background-file`, но эти параметры нельзя использовать вместе. Без обоих параметров шаблон форка не применяется автоматически.

```bash
ocr session list
ocr session compare <before-session-id> <after-session-id>
ocr session export --format md -o review.md
ocr session export --format html -o review.html
```

Без ID экспортируется последняя сессия текущего репозитория. Сравнение, экспорт и удаление доступны также в браузере.

## Сеть, фоновая работа и автозапуск

`--addr 127.0.0.1:5483` разрешает только локальный доступ. Для другого компьютера запустите с `--addr 0.0.0.0:5483` и откройте `http://РЕАЛЬНЫЙ_IP_СЕРВЕРА:5483`. Текущее значение по умолчанию — `0.0.0.0:5483`. Адрес `0.0.0.0` не является адресом для браузера.

При `403 forbidden host` для домена или публичного IP за NAT добавьте IP／домен сервера в `OCR_VIEWER_ALLOWED_HOSTS` через запятую и перезапустите процесс. Это проверка HTTP Host, а не ограничение IP клиентов. Не включайте схему, порт, путь, CIDR или `*`. Разрешите TCP 5483 от доверенных клиентов в межсетевом экране и облачной группе безопасности. Для публичного доступа используйте прокси с аутентификацией или VPN.

```bash
export OCR_VIEWER_ALLOWED_HOSTS="192.168.1.20,review.example.com"
ocr viewer --addr 0.0.0.0:5483 --open=never
```

Замените пример IP／домена реальными значениями. В Windows:

```powershell
$env:OCR_VIEWER_ALLOWED_HOSTS = "192.168.1.20,review.example.com"
ocr.cmd viewer --addr 0.0.0.0:5483 --open=never
```

`--open=never` запрещает открытие браузера, но не переводит процесс в фон. Временный фоновый запуск в Linux／macOS:

```bash
mkdir -p "$HOME/.local/state/ocr-viewer"
export OCR_VIEWER_ALLOWED_HOSTS="192.168.1.20,review.example.com"
nohup ocr viewer --addr 0.0.0.0:5483 --open=never > "$HOME/.local/state/ocr-viewer/viewer.log" 2>&1 < /dev/null &
echo $! > "$HOME/.local/state/ocr-viewer/viewer.pid"
tail -f "$HOME/.local/state/ocr-viewer/viewer.log"
```

`Ctrl+C` при просмотре лога не останавливает сервер. Перед остановкой проверьте, что сохранённый PID принадлежит нужному OCR. `nohup` не запускает процесс после перезагрузки.

| ОС | Постоянная работа и автозапуск |
| --- | --- |
| Linux | Пользовательская служба systemd, `systemctl --user enable --now ocr-viewer.service` и `sudo loginctl enable-linger "$(id -un)"`. linger запускает её при загрузке без входа пользователя. |
| Windows | Временно: `Start-Process -WindowStyle Hidden`. Постоянно: Планировщик заданий, триггер «При запуске», выполнение независимо от входа пользователя, настроенная учётная запись и необходимые реквизиты. |
| macOS | LaunchAgent в `~/Library/LaunchAgents/com.ocr.viewer.plist` с `RunAtLoad`／`KeepAlive`. Запускается после входа пользователя, а не до экрана входа. |

Сохраните `OCR_VIEWER_ALLOWED_HOSTS` и в автозапуске: `Environment=` для systemd, команда задания Windows, `EnvironmentVariables` для launchd. Укажите абсолютные пути OCR, Node.js, Git и PATH; используйте пользователя с настройками модели и логированием. Остановите прежний процесс на том же порту перед переходом на службу.

[Полные конфигурации, скрипт Windows, остановка, отключение и диагностика（на китайском）](https://github.com/buggen-null/open-code-review-enhanced/blob/v2.1.1/README.md#网页访问地址与端口放行).

## Частые команды

Запускайте в Git-репозитории, заменяйте ветки, пути и ID. В Windows можно использовать `npm.cmd`／`ocr.cmd`. `--resume` применяется к исходному диапазону／коммиту, но не к режиму рабочего дерева.

| Назначение | Команда |
| --- | --- |
| Обновление | `npm install -g open-code-review-enhanced@latest` |
| Версия／справка | `ocr --version` / `ocr --help` |
| Провайдер | `ocr config provider` |
| Модель | `ocr config model` |
| Проверка подключения | `ocr llm test` |
| Предпросмотр ревью | `ocr review --preview` |
| Ревью рабочего дерева | `ocr review` |
| Китайский контекст | `ocr review --default-prompt` |
| Разница веток | `ocr review --from main --to feature-branch` |
| Коммит | `ocr review --commit COMMIT_ID` |
| Выбор репозитория | `ocr review --repo "/path/to/repo"` |
| Сканирование файлов | `ocr scan --path src` |
| JSON | `ocr review --format json --output review.json` |
| Список／детали сессий | `ocr session list` / `ocr session show SESSION_ID` |
| Замечания | `ocr session comments SESSION_ID` |
| Продолжение ревью | `ocr review --from main --to feature-branch --resume SESSION_ID` |
| Сравнение | `ocr session compare BEFORE_ID AFTER_ID` |
| Markdown | `ocr session export SESSION_ID --format md -o review.md` |
| HTML | `ocr session export SESSION_ID --format html -o review.html` |
| Локальный Web | `ocr viewer --addr 127.0.0.1:5483` |
| Удалённый Web | `ocr viewer --addr 0.0.0.0:5483 --open=never` |
| Файл контекста | `ocr background-path` |

## Документация и исходный проект

- [Руководство CLI на китайском](https://github.com/buggen-null/open-code-review-enhanced/blob/v2.1.1/docs/cli-usage.zh-CN.md)
- [Расширения просмотрщика на китайском](https://github.com/buggen-null/open-code-review-enhanced/blob/v2.1.1/docs/viewer-enhancements.zh-CN.md)
- [Релиз 2.1.1](https://github.com/buggen-null/open-code-review-enhanced/blob/v2.1.1/docs/release-notes-2.1.1.md)：Добавлены установка для каждой ОС, удалённый доступ и разрешённые Host, фоновая работа, автозапуск и справочник команд. Функции ревью сохранены от 1.1.42.
- [Исходный код](https://github.com/buggen-null/open-code-review-enhanced/tree/v2.1.1) · [Релизы](https://github.com/buggen-null/open-code-review-enhanced/releases) · [Ошибки](https://github.com/buggen-null/open-code-review-enhanced/issues)
- [Документация исходного проекта](https://open-codereview.ai/docs): параметры сверяйте с текущим `ocr --help`.

Проект распространяется по [Apache-2.0](https://github.com/buggen-null/open-code-review-enhanced/blob/v2.1.1/LICENSE) с сохранением уведомлений об авторских правах и лицензии исходного проекта. Его бенчмарки, рейтинги и сертификаты не являются независимой оценкой этого форка. Проверяйте предложения AI с учётом кода и бизнес-требований.
