#define WIN32_LEAN_AND_MEAN
#include <windows.h>
#include <tlhelp32.h>

#include "core.h"

#define MAGIC 0x31424745u /* EGB1 */
#define MAX_LIFETIME 60

enum operation { OPERATION_LIST = 1, OPERATION_ADD = 2, OPERATION_REMOVE = 3, OPERATION_STOP = 4 };

/* Little-endian file formats shared with src/core/launcher/beacons.go. */
struct request {
    uint32_t magic, token;
    uint64_t deadline;
    /* The argument is a layer when adding and an ID when removing. */
    uint32_t operation, argument;
    float x, y;
};

struct response {
    uint32_t magic, token;
    int32_t result;
    uint32_t id, used, limit;
    struct beacon_record records[BEACON_SLOTS];
    int32_t order[BEACON_SLOTS];
};

_Static_assert(sizeof(struct request) == 32 && sizeof(struct response) == 224, "file format");

static HINSTANCE instance;
static UINT message;
static WCHAR folder[MAX_PATH];
static volatile LONG pending;
static volatile LONG finished;
static struct request request;
static struct response response;

static int path_for(WCHAR *path, const WCHAR *name) {
    if (lstrlenW(folder) + lstrlenW(name) >= MAX_PATH) return 0;
    lstrcpyW(path, folder);
    lstrcatW(path, name);
    return 1;
}

static void log_line(const char *text) {
    WCHAR path[MAX_PATH];
    char line[256];
    SYSTEMTIME now;
    DWORD written, size;
    if (!path_for(path, L"elden_guide_beacon.log")) return;
    HANDLE file = CreateFileW(path, FILE_APPEND_DATA, FILE_SHARE_READ, NULL, OPEN_ALWAYS,
                              FILE_ATTRIBUTE_NORMAL, NULL);
    if (file == INVALID_HANDLE_VALUE) return;
    GetLocalTime(&now);
    size = wsprintfA(line, "%04d-%02d-%02dT%02d:%02d:%02d  %.180s\r\n", now.wYear, now.wMonth,
                     now.wDay, now.wHour, now.wMinute, now.wSecond, text);
    WriteFile(file, line, size, &written, NULL);
    CloseHandle(file);
}

static int read_memory(uint64_t address, void *out, size_t size) {
    SIZE_T done;
    return ReadProcessMemory(GetCurrentProcess(), (const void *)address, out, size, &done) &&
           done == size;
}

static void place(uint64_t function, uint64_t view, uint32_t layer, const float *xy) {
    ((void (*)(void *, uint32_t, const float *))function)((void *)view, layer, xy);
}

static void remove_item(uint64_t function, uint64_t view, uint64_t item) {
    ((uint8_t(*)(void *, void *))function)((void *)view, (void *)item);
}

static struct beacon_env environment(void) {
    struct beacon_env env = {(uint64_t)GetModuleHandleW(NULL), beacon_functions, BEACON_FUNCTIONS,
                             read_memory, place, remove_item};
    return env;
}

static int contains(const WCHAR *text, const WCHAR *part) {
    int size = lstrlenW(part);
    for (; lstrlenW(text) >= size; text++)
        if (CompareStringOrdinal(text, size, part, size, TRUE) == CSTR_EQUAL) return 1;
    return 0;
}

/* Easy Anti-Cheat can be mapped without a module name under Proton, so its absence proves
 * nothing. Require the me3 host, which starts the game without the anti-cheat launcher. */
static int allowed_session(void) {
    MODULEENTRY32W module = {.dwSize = sizeof module};
    HANDLE list = CreateToolhelp32Snapshot(TH32CS_SNAPMODULE, GetCurrentProcessId());
    int host = 0, anti_cheat = 0;
    if (list == INVALID_HANDLE_VALUE) return 0;
    for (BOOL ok = Module32FirstW(list, &module); ok; ok = Module32NextW(list, &module)) {
        host |= contains(module.szModule, L"me3_mod_host") ||
                contains(module.szModule, L"me3-mod-host");
        anti_cheat |= contains(module.szModule, L"easyanticheat");
    }
    CloseHandle(list);
    return host && !anti_cheat;
}

static DWORD main_thread(void) {
    THREADENTRY32 thread = {.dwSize = sizeof thread};
    ULONGLONG oldest = ~0ull;
    DWORD id = 0;
    HANDLE list = CreateToolhelp32Snapshot(TH32CS_SNAPTHREAD, 0);
    if (list == INVALID_HANDLE_VALUE) return 0;
    for (BOOL ok = Thread32First(list, &thread); ok; ok = Thread32Next(list, &thread)) {
        FILETIME start, ignored[3];
        if (thread.th32OwnerProcessID != GetCurrentProcessId()) continue;
        HANDLE handle = OpenThread(THREAD_QUERY_INFORMATION, FALSE, thread.th32ThreadID);
        if (!handle) continue;
        if (GetThreadTimes(handle, &start, &ignored[0], &ignored[1], &ignored[2])) {
            ULONGLONG time = (ULONGLONG)start.dwHighDateTime << 32 | start.dwLowDateTime;
            if (time < oldest) {
                oldest = time;
                id = thread.th32ThreadID;
            }
        }
        CloseHandle(handle);
    }
    CloseHandle(list);
    return id;
}

/* Runs on the game's main thread while it collects window messages. */
static LRESULT CALLBACK on_message(int code, WPARAM removed, LPARAM data) {
    MSG *msg = (MSG *)data;
    if (code == HC_ACTION && removed == PM_REMOVE && msg->message == message &&
        InterlockedExchange(&pending, 0)) {
        struct beacon_env env = environment();
        struct beacon_state state;
        enum beacon_result listed, changed = BEACON_OK;
        if (request.operation == OPERATION_ADD)
            changed = beacon_add(&env, request.argument, request.x, request.y, &response.id);
        else if (request.operation == OPERATION_REMOVE)
            changed = beacon_remove(&env, request.argument);
        listed = beacon_list(&env, &state, response.records, response.order);
        if (listed == BEACON_OK) {
            response.used = (uint32_t)state.used;
            response.limit = state.limit;
        }
        response.result = (request.operation == OPERATION_LIST || request.operation == OPERATION_STOP)
                              ? listed : changed;
        msg->message = WM_NULL;
        InterlockedExchange(&finished, 1);
    }
    return CallNextHookEx(NULL, code, removed, data);
}

/* Leaves the result at -1 when the game was never asked. */
static void ask_game(void) {
    if (!allowed_session()) {
        log_line("Not started by me3 without Easy Anti-Cheat. Nothing was called");
        return;
    }
    DWORD thread = main_thread();
    HHOOK hook = message && thread
                     ? SetWindowsHookExW(WH_GETMESSAGE, on_message, instance, thread)
                     : NULL;
    if (!hook) {
        log_line("Cannot install the message hook. Nothing was called");
        return;
    }
    InterlockedExchange(&finished, 0);
    InterlockedExchange(&pending, 1);
    int posted = PostThreadMessageW(thread, message, 0, 0);
    for (int i = 0; posted && i < 300 && !finished; i++) Sleep(10);
    if (!finished && InterlockedExchange(&pending, 0)) {
        UnhookWindowsHookEx(hook);
        log_line("The game did not process the request. Nothing was called");
        return;
    }
    /* Already claimed by the game thread: wait for it to finish. */
    while (!finished) Sleep(10);
    UnhookWindowsHookEx(hook);
}

static uint64_t unix_time(void) {
    FILETIME now;
    GetSystemTimeAsFileTime(&now);
    return (((uint64_t)now.dwHighDateTime << 32 | now.dwLowDateTime) - 116444736000000000ull) /
           10000000;
}

static int read_request(const WCHAR *path) {
    uint8_t data[sizeof request + 1];
    DWORD size = 0;
    HANDLE file = CreateFileW(path, GENERIC_READ, FILE_SHARE_READ, NULL, OPEN_EXISTING, 0, NULL);
    if (file == INVALID_HANDLE_VALUE) return 0;
    BOOL ok = ReadFile(file, data, sizeof data, &size, NULL);
    CloseHandle(file);
    if (!ok || size != sizeof request) return 0;
    for (size_t i = 0; i < sizeof request; i++) ((uint8_t *)&request)[i] = data[i];
    uint64_t now = unix_time();
    return request.magic == MAGIC && request.deadline >= now &&
           request.deadline <= now + MAX_LIFETIME &&
           request.operation >= OPERATION_LIST && request.operation <= OPERATION_STOP;
}

static void write_response(void) {
    WCHAR draft[MAX_PATH], path[MAX_PATH], name[32];
    DWORD written = 0;
    wsprintfW(name, L"response-%08x", request.token);
    if (!path_for(draft, L"response.tmp") || !path_for(path, name)) return;
    HANDLE file =
        CreateFileW(draft, GENERIC_WRITE, 0, NULL, CREATE_ALWAYS, FILE_ATTRIBUTE_NORMAL, NULL);
    if (file == INVALID_HANDLE_VALUE) return;
    BOOL ok = WriteFile(file, &response, sizeof response, &written, NULL);
    CloseHandle(file);
    if (ok && written == sizeof response) MoveFileExW(draft, path, MOVEFILE_REPLACE_EXISTING);
}

/* Ask only the main visible window of this game process to close normally. */
static BOOL CALLBACK find_game_window(HWND window, LPARAM target) {
    DWORD pid = 0;
    GetWindowThreadProcessId(window, &pid);
    if (pid != GetCurrentProcessId() || !IsWindowVisible(window) || GetWindow(window, GW_OWNER) ||
        (GetWindowLongW(window, GWL_EXSTYLE) & WS_EX_TOOLWINDOW)) return TRUE;
    *(HWND *)target = window;
    return FALSE;
}

/* Claiming by rename lets the sender withdraw a request that was not started. */
static void serve(void) {
    WCHAR path[MAX_PATH], claimed[MAX_PATH];
    char text[128];
    if (!path_for(path, L"request") || !path_for(claimed, L"claimed") ||
        GetFileAttributesW(path) == INVALID_FILE_ATTRIBUTES ||
        !MoveFileExW(path, claimed, MOVEFILE_REPLACE_EXISTING))
        return;
    if (read_request(claimed)) {
        for (size_t i = 0; i < sizeof response; i++) ((volatile uint8_t *)&response)[i] = 0;
        response.magic = MAGIC;
        response.token = request.token;
        response.result = -1;
        ask_game();
        if (request.operation == OPERATION_STOP && response.result == BEACON_OK) {
            HWND window = NULL;
            EnumWindows(find_game_window, (LPARAM)&window);
            if (!window || request.deadline < unix_time() || !PostMessageW(window, WM_CLOSE, 0, 0))
                response.result = -1;
        }
        write_response();
        if (response.result > BEACON_OK) {
            log_line(beacon_message(response.result));
        } else if (!response.result && request.operation == OPERATION_STOP) {
            log_line("Requested normal game window close");
        } else if (!response.result && request.operation != OPERATION_LIST) {
            wsprintfA(text, "Beacon %s and verified | id=%u",
                      request.operation == OPERATION_ADD ? "added" : "removed",
                      request.operation == OPERATION_ADD ? response.id : request.argument);
            log_line(text);
        }
    } else {
        log_line("Invalid or expired request. Nothing was called");
    }
    DeleteFileW(claimed);
}

static DWORD WINAPI worker(void *unused) {
    (void)unused;
    DWORD size = GetModuleFileNameW(instance, folder, MAX_PATH);
    if (!size || size >= MAX_PATH) return 0;
    while (size && folder[size - 1] != L'\\' && folder[size - 1] != L'/') size--;
    folder[size] = 0;
    log_line("Loaded | waiting for requests. Offline use only");
    for (;; Sleep(100)) serve();
}

__declspec(dllexport) int beacon_mod_check(void) {
    struct beacon_env env = environment();
    struct beacon_state state;
    return beacon_check(&env, &state);
}

BOOL WINAPI DllMain(HINSTANCE module, DWORD reason, LPVOID reserved) {
    (void)reserved;
    if (reason == DLL_PROCESS_ATTACH) {
        instance = module;
        message = RegisterWindowMessageW(L"EldenGuideBeacon");
        DisableThreadLibraryCalls(module);
        HANDLE thread = CreateThread(NULL, 0, worker, NULL, 0, NULL);
        if (thread) CloseHandle(thread);
    }
    return TRUE;
}
