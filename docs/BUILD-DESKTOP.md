# Сборка десктопа

## Что нужно

- **Windows 10/11 x64** (основная цель), macOS или Linux.
- **Visual Studio 2022** с «Desktop development with C++».
- **CMake** 3.16+.
- **Qt 6.6+** (MSVC 2022 x64): Core, Gui, Widgets, Network, Svg, OpenGL,
  ImageFormats, 5Compat.
- **Python 3.10+**.
- **Git**.
- **7-Zip** (tdesktop использует при сборке зависимостей).
- **Go 1.23+** — для ядра.

Локально сейчас этих инструментов нет, поэтому основной путь — GitHub Actions.

Апстрим tdesktop разрабатывается в ветке `dev`, но для сборки фиксируем
релизный тег (сейчас `v7.5.1`), иначе сборка может внезапно сломаться.

## Ключи Telegram

Свой `api_id` и `api_hash` обязательны: официальный ключ зарезервирован за
Telegram. Получить: <https://my.telegram.org> → *API development tools*.

В CI это секреты репозитория:

- `TDESKTOP_API_ID`
- `TDESKTOP_API_HASH`

Локально они передаются в CMake:

```powershell
cmake -S build/desktop -B build/desktop/out `
  -G "Visual Studio 17 2022" -A x64 `
  -DCMAKE_PREFIX_PATH="C:\Qt\6.8.2\msvc2022_64" `
  -DTDESKTOP_API_ID=1234567 `
  -DTDESKTOP_API_HASH=ваш_хеш
```

Ключ попадает в бинарник — это нормально для клиента, но публиковать его
отдельно и коммитить в репозиторий нельзя.

## Порядок сборки

```bash
# 1. Go-ядро -> build/core/codef1xlink.dll
bash scripts/build-core.sh

# 2. Чистое дерево tdesktop + оверлей + патчи
python scripts/prepare-desktop-tree.py --destination build/desktop --ref v7.5.1

# 3. Конфигурация и сборка
cmake -S build/desktop -B build/desktop/out -G "Visual Studio 17 2022" -A x64 ^
  -DCMAKE_PREFIX_PATH="C:\Qt\6.8.2\msvc2022_64"
cmake --build build/desktop/out --config Release --target Telegram
```

Готовый `Telegram.exe` — в `build/desktop/out/Release/`.
Рядом положите `codef1xlink.dll`, иначе мост не загрузится.

## CI

`.github/workflows/desktop.yml` (ручной запуск):

1. ставит Qt и Go;
2. собирает `codef1xlink.dll`;
3. готовит дерево tdesktop;
4. конфигурирует и собирает `Telegram`;
5. выкладывает `Telegram.exe` и библиотеку артефактом.

Первый запуск почти наверняка упрётся в зависимости tdesktop — это нормально,
workflow нужен, чтобы итеративно чинить сборку в одинаковом окружении.

## Типичные проблемы

| Симптом | Причина |
|---|---|
| `Qt6 not found` | Неверный `CMAKE_PREFIX_PATH` или архитектура Qt |
| `Cannot find compiler` | Запуск не из Developer PowerShell |
| `LNK2019` на символах Qt | Не хватает модуля (`qtimageformats`, `qt5compat`) |
| `codef1xlink.dll` не найден | DLL не лежит рядом с `Telegram.exe` |
| Пустое окно настроек | Ядро не инициализировано, смотрите лог `codef1x::LastError()` |
| Сборка падает на сабмодулях | `git submodule update --init --recursive` |

## Подпись

Для тестов достаточно самоподписанного сертификата. Для релиза — покупной
code-signing сертификат, иначе SmartScreen будет предупреждать. Ключ хранится
только в секретах CI.
