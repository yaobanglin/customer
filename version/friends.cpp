#include "friends.h"
#include <vector>
#include "wxdata.h"
#include "wxutil.h"
#include "wxhelper.h"
#include "encoded.h"
#include "event.h"
#include <string.h>
#define LeftTreeOffset 0x23668F4

vector<WxFriendStruct> WxFriendList;
int findFriendInfo(const wchar_t* wxid);
void forEachFriendList(const std::function<bool(WxFriendStruct*)>& func);

int find_friend(int event, char* data, int len) {
    json jMsg = json::parse(data, data + len, nullptr, false);
    if (jMsg.is_discarded() == true)
    {
        return -1;
    }
    string wxid = jMsg["wxid"].get<string>();
    if (wxid.length() == 0) {
        return -1;
    }
    return findFriendInfo(utf8_to_unicode(wxid.c_str()).c_str());
}

void wxFriendToJson(WxFriendStruct* pFriend, json& jmsg) {
    jmsg["wxid"] = unicode_to_utf8((wchar_t*)(*(DWORD*)(pFriend->wxIdAddr)));
    jmsg["alias"] = unicode_to_utf8((wchar_t*)(*(DWORD*)(pFriend->wxNumberAddr)));
    jmsg["name"] = unicode_to_utf8((wchar_t*)(*(DWORD*)(pFriend->wxNickNameAddr)));
    jmsg["type"] = *(DWORD*)(pFriend->wxTypeAddr);
    jmsg["verify_flag"] = *(DWORD*)(pFriend->wxVerifyFlagAddr);
}

int findFriendInfo(const wchar_t* wxid) {
    forEachFriendList([&wxid](WxFriendStruct* pFriend)->bool {
        WxStringW* wWxId = (WxStringW*)pFriend->wxIdAddr;
        WxStringW* wWxNumber = (WxStringW*)pFriend->wxNumberAddr;
        if (wcsncmp(wWxId->buffer, wxid, wcslen(wxid)) == 0 ||
            (wWxNumber->buffer != NULL && wcsncmp(wWxNumber->buffer, wxid, wcslen(wxid)) == 0))
        {
            json jmsg;
            wxFriendToJson(pFriend, jmsg);
            responseJson(Event_FindFriend, jmsg);
            return false;
        }
        return true;
        });
    return 1;
}

int friend_list(int event, char* data, int len) {
    json friend_list = json::array();
    forEachFriendList([&friend_list](WxFriendStruct* pFriend)->bool {
        json jmsg;
        wxFriendToJson(pFriend, jmsg);
        friend_list.push_back(jmsg);
        if( friend_list.size() >= 100 ) {
            responseJson(Event_FriendList, friend_list);
            friend_list.clear();
        }
        return true;
        });
    if(friend_list.size() > 0 ) {
        responseJson(Event_FriendList, friend_list);
    }
    return 1;
}

void forEachFriendList(const std::function<bool(WxFriendStruct*)>& func) {
    DWORD WeChatWinBase = getWeChatWinBase();
    DWORD LeftTreeAddr = 0;
    DWORD RightTreeAddr = 0;
    DWORD LeftTreeHead = 0;
    DWORD baseAddr = WeChatWinBase + LeftTreeOffset;
    __asm {
        pushad;
        mov eax, dword ptr[baseAddr];
        mov eax, dword ptr[eax];
        mov eax, dword ptr[eax + 0x4C];
        mov ecx, dword ptr[eax];
        mov LeftTreeAddr, ecx;
        mov LeftTreeHead, eax;
        mov ecx, dword ptr[eax + 0x4];
        mov RightTreeAddr, ecx;
        popad;
    }

    while (1)
    {
        DWORD wxIdAddr = 0;
        DWORD wxNumberAddr = 0;
        DWORD wxNickNameAddr = 0;
        DWORD wxRemarkAddr = 0;
        DWORD wxTypeAddr = 0;
        DWORD wxVerifyFlagAddr = 0;

        __asm {
            pushad;
            mov eax, dword ptr[LeftTreeAddr];
            mov ecx, eax;
            add ecx, 0x30;
            mov wxIdAddr, ecx;
            mov ecx, eax;
            add ecx, 0x44;
            mov wxNumberAddr, ecx;
            mov ecx, eax;
            add ecx, 0x8C;
            mov wxNickNameAddr, ecx;
            mov ecx, eax;
            add ecx, 0x78;
            mov wxRemarkAddr, ecx;
            mov ecx, eax;
            add ecx, 0x70;
            mov wxTypeAddr, ecx;
            mov ecx, eax;
            add ecx, 0x74;
            mov wxVerifyFlagAddr, ecx;
            mov ecx, dword ptr[eax];
            mov LeftTreeAddr, ecx;
            popad;
        }
        if (func != NULL) {
            WxFriendStruct f(wxIdAddr, wxNumberAddr, wxNickNameAddr, wxRemarkAddr, wxTypeAddr, wxVerifyFlagAddr);
            if (!func(&f)) {
                break;
            }
        }
        if (LeftTreeAddr == LeftTreeHead)
        {
            break;
        }
    }
}

void GetFriendList()
{
    forEachFriendList([](WxFriendStruct* pFriend)->bool {
        WxFriendList.push_back(*pFriend);
        return true;
        });
}