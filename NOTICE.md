# Авторство и лицензии

## Codef1xGram

Собственный код проекта распространяется под GNU GPL v3 или более поздней
версией (`GPL-3.0-or-later`). Полный текст — в [LICENSE](LICENSE).

## Telegram Desktop

Клиент основан на [telegramdesktop/tdesktop](https://github.com/telegramdesktop/tdesktop).

Copyright (c) Telegram Messenger LLP, Telegram FZ-LLC и участники проекта
Telegram Desktop. Telegram Desktop распространяется под GNU GPL v3
(с исключением для OpenSSL). Условия и авторство сохраняются.

Telegram — товарный знак Telegram Messenger LLP. Codef1xGram не связан с
Telegram и не претендует на этот знак.

## NebulaGram

Идея архитектуры «апстрим + оверлей + микро-патчи», JSON-фасад ядра и
структура `core/` вдохновлены проектом
[NebulaGram](https://github.com/BBGGVP5/NebulaGram) (автор BBGGVP5),
лицензия `GPL-2.0-or-later`.

Если код NebulaGram копируется в этот репозиторий, он остаётся под
`GPL-2.0-or-later`, что совместимо с GPLv3. Указывайте источник и автора в
коммите и в этом файле.

## Сторонние компоненты

- **Xray-core** — MPL-2.0, подключается в `runtime/xray`.
- **Qt** — LGPLv3 / коммерческая, зависит от сборки tdesktop.
- **OpenSSL** — Apache-2.0.
- Остальные зависимости tdesktop сохраняют собственные лицензии.

Перед публикацией бинарников проверьте, что все обязательные тексты лицензий и
уведомления об авторстве включены в установщик.
