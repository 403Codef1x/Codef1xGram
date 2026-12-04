#pragma once

#include <string>

namespace codef1x {

// Загружает codef1xlink.{dll,so,dylib} и инициализирует ядро.
// dir — каталог состояния; пустая строка — каталог конфигурации пользователя.
bool Init(const std::string &dir);

// Вызывает метод ядра и возвращает JSON-ответ.
std::string Call(const std::string &method, const std::string &payload);

// Освобождает библиотеку. Повторный Init после Shutdown снова загрузит её.
void Shutdown();

// Текст последней ошибки загрузки/инициализации.
const std::string &LastError();

} // namespace codef1x
