#include "wxutil.h"
#include <strstream>
#include "wxhelper.h"
#include "encoded.h"
#include "event.h"
#define CheckLoginOffset 0x2366538

DWORD getWeChatWinBase()
{
	return (DWORD)GetModuleHandleA("WeChatWin.dll");
}

BOOL isWxLogin()
{
	DWORD CheckLoginAddr = getWeChatWinBase() + CheckLoginOffset;
	return *(BOOL *)CheckLoginAddr;
}

string wxVersion()
{
	DWORD wxBaseAddress = getWeChatWinBase();
	WCHAR VersionFilePath[MAX_PATH];
	if (GetModuleFileName((HMODULE)wxBaseAddress, VersionFilePath, MAX_PATH) == 0)
	{
		return FALSE;
	}
	string asVer = "";
	VS_FIXEDFILEINFO *pVsInfo;
	unsigned int iFileInfoSize = sizeof(VS_FIXEDFILEINFO);
	int iVerInfoSize = GetFileVersionInfoSize(VersionFilePath, NULL);
	if (iVerInfoSize != 0)
	{
		char *pBuf = new char[iVerInfoSize];
		if (GetFileVersionInfo(VersionFilePath, 0, iVerInfoSize, pBuf))
		{
			if (VerQueryValue(pBuf, TEXT("\\"), (void **)&pVsInfo, &iFileInfoSize))
			{

				int s_major_ver = (pVsInfo->dwFileVersionMS >> 16) & 0x0000FFFF;

				int s_minor_ver = pVsInfo->dwFileVersionMS & 0x0000FFFF;

				int s_build_num = (pVsInfo->dwFileVersionLS >> 16) & 0x0000FFFF;

				int s_revision_num = pVsInfo->dwFileVersionLS & 0x0000FFFF;
				strstream wxVer;
				wxVer << s_major_ver << "." << s_minor_ver << "." << s_build_num << "." << s_revision_num;
				wxVer >> asVer;
			}
		}
		delete[] pBuf;
	}
	return asVer;
}

BOOL isWxVersionValid()
{
	if (wxVersion() == "3.7.0.30")
	{
		return TRUE;
	}
	return FALSE;
}

BOOL isProcessWeChat()
{
	char szFileFullPath[MAX_PATH] = {0};
	GetModuleFileNameA(NULL, szFileFullPath, MAX_PATH);
	int length = ::strlen(szFileFullPath);
	string szFile(szFileFullPath);
	size_t pos = szFile.find_last_of('\\');
	string szProcessName = szFile.substr(pos + 1, szFile.length() - pos - 1);
	if (szProcessName == "WeChat.exe")
	{
		return TRUE;
	}
	return FALSE;
}
string getString(DWORD addr) {
	string utf8_str;
	if (*(DWORD *)addr == 0)
    {
        utf8_str = "";
    }
    else if (*(DWORD *)(addr + 0x14) == 0xF)
    {
        utf8_str = string((char *)addr, *(int *)(addr + 0x10));
    }
    else
    {
    	utf8_str = string((char *)(*(DWORD *)addr), *(int *)(addr + 0x10));
    }
	return utf8_str;
}

string getSelfWxid()
{
	if (!isWxLogin()) return "";
	return getString(getWeChatWinBase() + 0x236607C);
	// DWORD addr = getWeChatWinBase() + 0x236607C;
	// string wxid;
	// if (*(DWORD *)(addr + 0x14) == 0xF)
	// {
	// 	wxid = string((char *)addr, *(int *)(addr + 0x10));
	// }
	// else
	// {
	// 	wxid = string((char *)(*(DWORD *)addr), *(int *)(addr + 0x10));
	// }
	// return wxid;
}

#define LogoutParam1Offset 0x7AE9C438 - 0x78F80000
#define LogoutParam2Offset 0x7AE9C428 - 0x78F80000
#define LogoutParam3Offset 0x7AE9C47C - 0x78F80000

BOOL logout()
{
    if (!isWxLogin())
        return FALSE;
    DWORD arr[955] = {0};
    DWORD WeChatWin = getWeChatWinBase();
    arr[0] = WeChatWin + LogoutParam1Offset;
    arr[1] = WeChatWin + LogoutParam2Offset;
    arr[2] = WeChatWin + LogoutParam3Offset;
    arr[3] = 0x3C0A16;
    arr[4] = 0x1;
    __asm {
        pushad;
        pushfd;
        lea esi,arr;
        mov eax,dword ptr [esi];
        push 0x0;
        push 0x0;
        push 0x0;
        push 0x2C6;
        mov ecx,esi;
        call dword ptr ds: [eax];
        popfd;
        popad;
    }
    return (isWxLogin() == 0);
}


int getSelfInfo(int event, char *data, int len) {
	if (!isWxLogin()) return -1;
	json info;
	info["wxid"] = getSelfWxid();
	info["alias"] =  getString(getWeChatWinBase() + 0x2366548);
	info["name"] =  getString(getWeChatWinBase() + 0x23660F4);
	responseJson(Event_SelfInfo, info);
	return 1;
}