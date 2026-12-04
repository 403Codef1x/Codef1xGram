// Command cabi собирается в разделяемую библиотеку codef1xlink:
//
//	go build -buildmode=c-shared -o codef1xlink.dll ./cabi
//
// Экспортируется три функции: Codef1xInit, Codef1xCall и Codef1xFree.
package main

/*
#include <stdlib.h>
*/
import "C"

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"unsafe"

	"github.com/codef1x/Codef1xGram/core/api"
	"github.com/codef1x/Codef1xGram/core/store"
	_ "github.com/codef1x/Codef1xGram/runtime/xray"
)

var (
	mu     sync.RWMutex
	client *api.API
)

// Codef1xInit инициализирует ядро. dir — каталог для codef1x.json;
// пустая строка означает каталог конфигурации пользователя.
// Возвращает пустую строку при успехе или текст ошибки.
//
//export Codef1xInit
func Codef1xInit(dir *C.char) *C.char {
	base := C.GoString(dir)
	if base == "" {
		if configDir, err := os.UserConfigDir(); err == nil {
			base = filepath.Join(configDir, "Codef1xGram")
		} else {
			base = "."
		}
	}

	st, err := store.Open(filepath.Join(base, "codef1x.json"))
	if err != nil {
		return C.CString("init: " + err.Error())
	}

	mu.Lock()
	client = api.New(st)
	mu.Unlock()

	return C.CString("")
}

// Codef1xCall вызывает метод ядра. Возвращает JSON:
// {"ok":true,"result":...} или {"ok":false,"error":"..."}.
// Результат нужно освободить через Codef1xFree.
//
//export Codef1xCall
func Codef1xCall(method *C.char, payload *C.char) *C.char {
	name := C.GoString(method)
	body := json.RawMessage(C.GoString(payload))

	mu.RLock()
	current := client
	mu.RUnlock()

	if current == nil {
		return encode(map[string]any{"ok": false, "error": "core is not initialized"})
	}

	result, err := current.Call(name, body)
	if err != nil {
		return encode(map[string]any{"ok": false, "error": err.Error()})
	}
	return encode(map[string]any{"ok": true, "result": result})
}

// Codef1xFree освобождает строку, полученную из Codef1xInit/Codef1xCall.
//
//export Codef1xFree
func Codef1xFree(value *C.char) {
	C.free(unsafe.Pointer(value))
}

func encode(value any) *C.char {
	data, err := json.Marshal(value)
	if err != nil {
		return C.CString(`{"ok":false,"error":"encode failed"}`)
	}
	return C.CString(string(data))
}

func main() {}
