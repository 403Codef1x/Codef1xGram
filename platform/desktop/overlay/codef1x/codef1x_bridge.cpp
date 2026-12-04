#include "codef1x_bridge.h"

#ifdef _WIN32
#include <windows.h>
#else
#include <dlfcn.h>
#endif

namespace codef1x {
namespace {

using InitFn = const char *(*)(const char *);
using CallFn = const char *(*)(const char *, const char *);
using FreeFn = void (*)(const char *);

void *handle = nullptr;
InitFn initFn = nullptr;
CallFn callFn = nullptr;
FreeFn freeFn = nullptr;
std::string lastError;

std::string libraryName() {
#ifdef _WIN32
    return "codef1xlink.dll";
#elif defined(__APPLE__)
    return "libcodef1xlink.dylib";
#else
    return "libcodef1xlink.so";
#endif
}

template <typename T>
T resolve(const char *name) {
#ifdef _WIN32
    return reinterpret_cast<T>(GetProcAddress(static_cast<HMODULE>(handle), name));
#else
    return reinterpret_cast<T>(dlsym(handle, name));
#endif
}

bool load() {
    if (handle) {
        return true;
    }

    const std::string name = libraryName();
#ifdef _WIN32
    handle = static_cast<void *>(LoadLibraryA(name.c_str()));
#else
    handle = dlopen(name.c_str(), RTLD_NOW | RTLD_LOCAL);
#endif

    if (!handle) {
        lastError = "cannot load " + name;
        return false;
    }

    initFn = resolve<InitFn>("Codef1xInit");
    callFn = resolve<CallFn>("Codef1xCall");
    freeFn = resolve<FreeFn>("Codef1xFree");

    if (!initFn || !callFn || !freeFn) {
        lastError = name + " has no Codef1x exports";
        Shutdown();
        return false;
    }
    return true;
}

} // namespace

bool Init(const std::string &dir) {
    if (!load()) {
        return false;
    }

    const char *error = initFn(dir.c_str());
    if (!error) {
        return true;
    }

    lastError = error;
    freeFn(error);
    return false;
}

std::string Call(const std::string &method, const std::string &payload) {
    if (!load()) {
        return R"({"ok":false,"error":"core library is not loaded"})";
    }

    const char *raw = callFn(method.c_str(), payload.c_str());
    if (!raw) {
        return R"({"ok":false,"error":"core returned no data"})";
    }

    std::string result(raw);
    freeFn(raw);
    return result;
}

void Shutdown() {
    initFn = nullptr;
    callFn = nullptr;
    freeFn = nullptr;

    if (!handle) {
        return;
    }

#ifdef _WIN32
    FreeLibrary(static_cast<HMODULE>(handle));
#else
    dlclose(handle);
#endif
    handle = nullptr;
}

const std::string &LastError() {
    return lastError;
}

} // namespace codef1x
