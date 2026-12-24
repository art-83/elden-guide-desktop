#define WIN32_LEAN_AND_MEAN
#include <windows.h>

/* Exercises the DLL inside a process that is not the game. */
void start(void) {
    MSG msg;
    WIN32_FIND_DATAW found;
    /* A module with the me3 host name lets the request reach the message hook. */
    LoadLibraryW(L"me3_mod_host.dll");
    HMODULE dll = LoadLibraryW(L"elden_guide_beacon.dll");
    int (*check)(void) = (int (*)(void))GetProcAddress(dll, "beacon_mod_check");
    if (!dll || !check) ExitProcess(100);
    if (check() != 1) ExitProcess(101);
    for (int i = 0; i < 1000; i++, Sleep(10)) {
        while (PeekMessageW(&msg, NULL, 0, 0, PM_REMOVE)) DispatchMessageW(&msg);
        if (FindFirstFileW(L"request", &found) == INVALID_HANDLE_VALUE &&
            FindFirstFileW(L"claimed", &found) == INVALID_HANDLE_VALUE)
            ExitProcess(42);
    }
    ExitProcess(102);
}
