#include "wxhelper.h"

BOOL APIENTRY DllMain(HMODULE hModule,
                      DWORD ul_reason_for_call,
                      LPVOID lpReserved)
{
    switch (ul_reason_for_call)
    {
    case DLL_PROCESS_ATTACH:
    {
        ::LoadLibrary(TEXT("C:\\Windows\\System32\\VERSION.dll"));
        HANDLE hThread = CreateThread(NULL, 0, (LPTHREAD_START_ROUTINE)Init, hModule, 0, NULL);
        // CloseHandle(hThread);
    }
    break;
    case DLL_THREAD_ATTACH:
    case DLL_THREAD_DETACH:
    case DLL_PROCESS_DETACH:
        break;
    }
    return TRUE;
}