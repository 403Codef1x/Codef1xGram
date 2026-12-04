# Реестр хуков — desktop

Каждый патч в `patches/desktop/` обязан быть описан здесь. Патч без записи не
принимается: см. [docs/UPSTREAM.md](../docs/UPSTREAM.md).

| Патч | Файл апстрима | Якорь | Назначение | Строк |
|---|---|---|---|---|
| `0001-cmake-codef1x.patch` | `Telegram/CMakeLists.txt` | после `add_subdirectory(SourceFiles)` | Подключает оверлей `codef1x` и линкует мост | +3 |
| `0002-application-init-core.patch` | `Telegram/SourceFiles/core/application.cpp` | `Application::start()` | Инициализирует Go-ядро | +3 |
| `0003-settings-entry.patch` | `Telegram/SourceFiles/settings/settings_main.cpp` | `fillSections()` | Пункт «Настройки Codef1xGram» | +5 |

Пока ни один патч не создан: сначала собираем чистый tdesktop, затем добавляем
хуки по одному и проверяем сборку. Правила те же, что у NebulaGram:

1. Не переименовывать и не переформатировать апстрим.
2. Вставлять строки, а не менять существующие.
3. Не трогать горячие файлы (`history_inner_widget.cpp`, `chat_message.cpp`).
4. Вся логика — в оверлее, в патче только вызов.
