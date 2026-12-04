# Codef1xGram

**Ваш Telegram. Ваш стиль. Ваш ПК.**

Неофициальный клиент Telegram для Windows, macOS и Linux: свой экран настроек,
гибкое оформление и встроенный туннель Codef1xLink.

Проект повторяет идею [NebulaGram](https://github.com/BBGGVP5/NebulaGram), но для
десктопа. За основу берётся официальный **Telegram Desktop**
([tdesktop](https://github.com/telegramdesktop/tdesktop)), а не Android/iOS-клиент.

> **Статус:** ранний каркас. Пока нет собранного установщика: готовы структура
> репозитория, Go-ядро с JSON-фасадом, C-ABI-мост и CI. Экран настроек и
> оформление — следующие шаги.

---

## Идея

NebulaGram не переписывает Telegram, а собирает форк из трёх слоёв:

1. **чистый апстрим** в `vendor/` (не редактируется);
2. **оверлей** — новые файлы проекта поверх апстрима;
3. **микро-патчи** — 1–3 строки в файлах апстрима.

Codef1xGram использует ту же модель, но с базой `telegramdesktop/tdesktop`
(C++ / Qt). Общая логика (серверы, подписки, настройки, туннель) живёт в Go и
подключается к клиенту через C-ABI.

## Структура

```
Codef1xGram/
├── core/                 Go-ядро: модель, хранилище, ссылки, настройки, API
├── runtime/xray/         адаптер Xray-core (заглушка, фаза 2)
├── bind/cabi/            C-ABI: libcodef1xlink.{dll,so,dylib}
├── platform/desktop/     оверлей для tdesktop (C++ / CMake)
├── patches/desktop/      микро-патчи апстрима + реестр хуков
├── scripts/              подготовка дерева, сборка ядра, оверлей
├── docs/                 архитектура, план, сборка
└── .github/workflows/    CI: тесты ядра и сборка десктопа
```

## Быстрый старт (ядро)

```bash
go test ./...        # из core/
bash scripts/build-core.sh
```

Сборка клиента — по официальной схеме tdesktop: сначала
`Telegram/build/prepare/win.bat` собирает Qt и зависимости, затем
`configure.bat` и CMake. Пошагово — в [docs/BUILD-DESKTOP.md](docs/BUILD-DESKTOP.md).

Подробности — в [docs/PLAN.md](docs/PLAN.md), [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md)
и [docs/BUILD-DESKTOP.md](docs/BUILD-DESKTOP.md). Секреты CI — в
[docs/SECRETS.md](docs/SECRETS.md).

## Лицензия

Проект распространяется под **GNU GPL v3 или более поздней версией**
(`GPL-3.0-or-later`), потому что Telegram Desktop лицензирован так же. Код
NebulaGram, если он переиспользуется, лицензирован под `GPL-2.0-or-later` и
совместим с GPLv3.
Авторство Telegram и сторонних компонентов сохраняется — см. [NOTICE.md](NOTICE.md).

Codef1xGram — независимый неофициальный клиент. Проект не связан с Telegram
Messenger и использует собственные название и логотип.
