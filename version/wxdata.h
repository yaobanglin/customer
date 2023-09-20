#ifndef WXDATA_H
#define WXDATA_H
#include <string>
#include "win.h"
using namespace std;
typedef struct WxStringW
{
    wchar_t *buffer = NULL;
    DWORD length = 0;
    DWORD maxLength = 0;
    DWORD fill1 = 0;
    DWORD fill2 = 0;
    WxStringW() {}
    WxStringW(wstring &str)
    {
        buffer = (wchar_t *)str.c_str();
        length = str.length();
        maxLength = str.length() * 2;
    }
    WxStringW(const wchar_t *pStr)
    {
        buffer = (wchar_t *)pStr;
        length = wcslen(pStr);
        maxLength = wcslen(pStr) * 2;
    }
    WxStringW(int tmp)
    {
        buffer = NULL;
        length = 0x0;
        maxLength = 0x0;
    }
    WxStringW(wchar_t *pStr)
    {
        buffer = pStr;
        length = wcslen(pStr);
        maxLength = wcslen(pStr) * 2;
    }
    void set_value(const wchar_t *pStr)
    {
        buffer = (wchar_t *)pStr;
        length = wcslen(pStr);
        maxLength = wcslen(pStr) * 2;
    }
} WxString;

struct WxFriendStruct
{
    DWORD wxIdAddr;
    DWORD wxNumberAddr;
    DWORD wxNickNameAddr;
    DWORD wxRemarkAddr;
    DWORD wxTypeAddr;
    DWORD wxVerifyFlagAddr;
    WxFriendStruct(DWORD wxIdAddr, DWORD wxNumberAddr,
                   DWORD wxNickNameAddr, DWORD wxRemarkAddr,
                   DWORD wxTypeAddr, DWORD wxVerfifyFlagAddr)
    {
        this->wxIdAddr = wxIdAddr;
        this->wxNumberAddr = wxNumberAddr;
        this->wxNickNameAddr = wxNickNameAddr;
        this->wxRemarkAddr = wxRemarkAddr;
        this->wxTypeAddr = wxTypeAddr;
        this->wxVerifyFlagAddr = wxVerfifyFlagAddr;
    }
};
#endif