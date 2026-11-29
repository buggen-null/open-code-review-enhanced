# Open Code Review Enhanced · Расширенная версия

**AI CLI для ревью кода с китайским интерфейсом, управлением задачами в браузере и отслеживанием результатов.**

`open-code-review-enhanced` — независимо поддерживаемый форк [Alibaba Open Code Review](https://github.com/alibaba/open-code-review). Команда после установки — `ocr`. Проверка Git diff, сканирование целых файлов, настройка моделей и запись сессий унаследованы от исходного проекта.

[![npm](https://img.shields.io/npm/v/open-code-review-enhanced?label=npm&color=2563eb)](https://www.npmjs.com/package/open-code-review-enhanced)
[![License: Apache-2.0](https://img.shields.io/badge/License-Apache--2.0-blue.svg)](https://github.com/buggen-null/open-code-review-enhanced/blob/v1.1.42/LICENSE)

[简体中文](https://github.com/buggen-null/open-code-review-enhanced/blob/v1.1.42/README.md) · [日本語](https://github.com/buggen-null/open-code-review-enhanced/blob/v1.1.42/docs/i18n/README.ja-JP.md) · [한국어](https://github.com/buggen-null/open-code-review-enhanced/blob/v1.1.42/docs/i18n/README.ko-KR.md) · [Русский](https://github.com/buggen-null/open-code-review-enhanced/blob/v1.1.42/docs/i18n/README.ru-RU.md)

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

Настройте провайдера, API key и модель. Если другой глобальный пакет предоставляет команду `ocr`, устраните конфликт. Стабильная версия в `latest` — `1.1.42`; тестовый канал `test` ведётся отдельно.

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

## Документация и исходный проект

- [Руководство CLI на китайском](https://github.com/buggen-null/open-code-review-enhanced/blob/v1.1.42/docs/cli-usage.zh-CN.md)
- [Расширения просмотрщика на китайском](https://github.com/buggen-null/open-code-review-enhanced/blob/v1.1.42/docs/viewer-enhancements.zh-CN.md)
- [Релиз 1.1.42](https://github.com/buggen-null/open-code-review-enhanced/blob/v1.1.42/docs/release-notes-1.1.42.md): обновлены описание пакета, список расширений и ссылки. Функции ревью сохранены от 1.1.41.
- [Исходный код](https://github.com/buggen-null/open-code-review-enhanced/tree/v1.1.42) · [Релизы](https://github.com/buggen-null/open-code-review-enhanced/releases) · [Ошибки](https://github.com/buggen-null/open-code-review-enhanced/issues)
- [Документация исходного проекта](https://open-codereview.ai/docs): параметры сверяйте с текущим `ocr --help`.

Проект распространяется по [Apache-2.0](https://github.com/buggen-null/open-code-review-enhanced/blob/v1.1.42/LICENSE) с сохранением уведомлений об авторских правах и лицензии исходного проекта. Его бенчмарки, рейтинги и сертификаты не являются независимой оценкой этого форка. Проверяйте предложения AI с учётом кода и бизнес-требований.
