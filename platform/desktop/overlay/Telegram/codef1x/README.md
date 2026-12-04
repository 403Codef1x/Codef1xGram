# Оверлей десктопа

Содержимое этой папки копируется **поверх** дерева `telegramdesktop/tdesktop`
перед сборкой. Здесь только новые файлы проекта: ничего из апстрима не
перезаписывается без необходимости. Путь повторяет структуру tdesktop:
`overlay/Telegram/codef1x` попадает в `<tdesktop>/Telegram/codef1x`.

## Что уже есть

```
Telegram/codef1x/
├── CMakeLists.txt       статическая библиотека-мост
├── codef1x_bridge.h     публичный C++ API
└── codef1x_bridge.cpp   загрузка codef1xlink.* и вызов Codef1xCall
```

Мост не зависит от внутренностей tdesktop: он только грузит разделяемую
библиотеку Go-ядра и отдаёт JSON. Благодаря этому его можно тестировать
отдельно и переиспользовать в любой версии клиента.

## Как подключить к tdesktop

Патчи из `patches/desktop/` добавляют три точки входа:

1. `Telegram/CMakeLists.txt` — `add_subdirectory(codef1x)` и линковка
   `codef1x_bridge` с `Telegram`.
2. `Telegram/SourceFiles/core/application.cpp` — `codef1x::Init(...)` при
   старте приложения.
3. `Telegram/SourceFiles/settings/settings_main.cpp` — пункт
   «Настройки Codef1xGram».

Экран настроек рендерит `settings.Menu()` из ядра: секции, строки, типы
виджетов и команды. Значения сохраняются через `settings.set`, поэтому UI не
хранит собственную копию настроек.

## Следующие шаги

- Экран `codef1x_settings` на виджетах tdesktop (`Ui::Settings::Section`).
- Локализация: ключи `codef1x_settings_*` в `.lng`-файлах оверлея.
- Подключение прокси через `MTP::ProxyData` (SOCKS5, который поднимает ядро).
- Установщик: положить `codef1xlink.dll` рядом с `Telegram.exe`.
