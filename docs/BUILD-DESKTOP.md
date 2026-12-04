# Сборка десктопа

## Что нужно

- **Windows 10/11 x64** — основная цель.
- **Visual Studio 2022** с «Desktop development with C++» и toolset **14.44**.
- **Python 3.10+** в `PATH`.
- **Git**.
- **Go 1.23+** — для ядра Codef1xLink.
- **~25 ГБ свободного места**.
- **CMake** (идёт с Visual Studio).

Отдельно ставить Qt **не нужно**: `prepare/win.bat` собирает статический
Qt 6.12.0 и все зависимости сам. Это долго (часы) и требует терпения, зато
потом `Telegram.exe` не тащит за собой Qt DLL.

Апстрим разрабатывается в ветке `dev`, но мы фиксируем релизный тег
(сейчас `v7.5.1`), иначе сборка может внезапно сломаться.

## Ключи Telegram

Свой `api_id` и `api_hash` обязательны: официальный ключ зарезервирован за
Telegram. Получить: <https://my.telegram.org> → *API development tools*.

В CI это секреты репозитория `TDESKTOP_API_ID` и `TDESKTOP_API_HASH`
(см. [SECRETS.md](SECRETS.md)).

Локально они передаются в `configure.bat`:

```bat
configure.bat x64 -D TDESKTOP_API_ID=1234567 -D TDESKTOP_API_HASH=ваш_хеш
```

Ключ попадает в бинарник — это нормально для клиента, но публиковать его
отдельно и коммитить в репозиторий нельзя.

## Порядок сборки

Все команды — из **Native Tools Command Prompt for VS 2022 x64** с toolset
14.44 (`vcvars64.bat -vcvars_ver=14.44`).

```bat
:: 1. Go-ядро -> dist\codef1xlink.dll
bash scripts/build-core.sh

:: 2. Чистое дерево tdesktop + оверлей + патчи
python scripts/prepare-desktop-tree.py --destination build/desktop --ref v7.5.1

:: 3. Зависимости: Qt 6.12.0, OpenSSL, FFmpeg и остальное.
::    Первый раз — часы. Кэш лежит в build\Libraries и build\ThirdParty.
build\desktop\Telegram\build\prepare\win.bat skip-release silent

:: 4. Конфигурация
cd build\desktop\Telegram
configure.bat x64 -D TDESKTOP_API_ID=1234567 -D TDESKTOP_API_HASH=ваш_хеш -D CMAKE_CONFIGURATION_TYPES=Debug

:: 5. Сборка
cd ..
cmake --build out --config Debug --parallel
```

Готовый `Telegram.exe` — в `build\desktop\out\Debug\`. Рядом положите
`codef1xlink.dll`, иначе мост не загрузится.

### Release

Для Release нужен Qt с release-конфигурацией, поэтому шаг 3 запускается без
`skip-release`:

```bat
build\desktop\Telegram\build\prepare\win.bat silent
```

Дальше `configure.bat` и сборка с `-D CMAKE_CONFIGURATION_TYPES=Release` и
`--config Release`. Это дольше и требует больше диска.

## CI

`.github/workflows/desktop.yml` (ручной запуск) повторяет официальный
workflow tdesktop:

1. освобождает диск раннера;
2. клонирует tdesktop `v7.5.1` с сабмодулями;
3. копирует оверлей и применяет патчи;
4. включает MSVC x64 / SDK 10.0.26100.0 / toolset 14.44;
5. кэширует `TBuild\ThirdParty` и `TBuild\Libraries\win64`;
6. собирает `codef1xlink.dll`;
7. запускает `prepare/win.bat skip-release silent`;
8. конфигурирует и собирает Debug;
9. пакует `Telegram.exe` + `codef1xlink.dll` в zip-артефакт.

Первый запуск без кэша идёт несколько часов. Последующие — заметно быстрее.
Если сборка упала, смотрите шаг, на котором это произошло: чаще всего это
зависимости, а не наш код.

## Типичные проблемы

| Симптом | Причина |
|---|---|
| `Could not find Boost` | Не запускался `prepare/win.bat` |
| `Qt6 not found` | Не запускался `prepare/win.bat` или не тот toolset |
| `Cannot find compiler` | Запуск не из Native Tools Command Prompt |
| `Platform environment variable is not set` | То же: нужен vcvars |
| `codef1xlink.dll` не найден | DLL не лежит рядом с `Telegram.exe` |
| Пустое окно настроек | Ядро не инициализировано, смотрите `codef1x::LastError()` |
| Не хватает места | Кэш и `build/` занимают десятки ГБ |

## Подпись

Для тестов достаточно самоподписанного сертификата. Для релиза — покупной
code-signing сертификат, иначе SmartScreen будет предупреждать. Ключ хранится
только в секретах CI.
