# Реестр хуков — desktop

Каждый патч в `patches/desktop/` обязан быть описан здесь. Патч без записи не
принимается: см. [docs/UPSTREAM.md](../docs/UPSTREAM.md).

| Патч | Файл апстрима | Якорь | Назначение | Строк |
|---|---|---|---|---|
| `0001-cmake-codef1x.patch` | `Telegram/CMakeLists.txt` | после `add_subdirectory(codegen)`; после `set_target_properties(Telegram PROPERTIES AUTOMOC ON)` | Подключает оверлей `codef1x` и линкует мост | +3 |
| `0002-application-init-core.patch` | `Telegram/SourceFiles/core/application.cpp` | старт приложения | Инициализирует Go-ядро | +3 |
| `0003-settings-entry.patch` | `Telegram/SourceFiles/settings/settings_main.cpp` | список разделов | Пункт «Настройки Codef1xGram» | +5 |

## 0001 — CMake

Две вставки, без изменения существующих строк:

- `add_subdirectory(codef1x)` — оверлей лежит в `Telegram/codef1x`;
- `target_link_libraries(Telegram PRIVATE codef1x_bridge)` — мост попадает в
  итоговый `Telegram.exe`.

Патч проверен на `v7.5.1` через `git apply --check`.

Остальные патчи появятся после того, как чистая сборка и мост пройдут CI.

## Правила

1. Не переименовывать и не переформатировать апстрим.
2. Вставлять строки, а не менять существующие.
3. Не трогать горячие файлы (`history_inner_widget.cpp`, `chat_message.cpp`).
4. Вся логика — в оверлее, в патче только вызов.
