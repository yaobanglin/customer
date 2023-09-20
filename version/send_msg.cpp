#include "json.hpp"
#include "wxdata.h"
#include "wxutil.h"
#include "encoded.h"
#include "win.h"
using namespace nlohmann;

bool send_text(json &jMsg);
bool send_img(json &jMsg);
int send_message(int event, char *data, int len)
{
    json jMsg = json::parse(data, data + len, nullptr, false);
    if (jMsg.is_discarded() == true)
    {
        return -1;
    }
    int type = jMsg["type"].get<int>();
    bool ret = false;
    switch (type)
    {
    case 1:
        ret = send_text(jMsg);
        break;
    case 3:
        ret = send_img(jMsg);
        break;
    default:
        return -1;
    }
    return ret ? 1 : 0;
}

#define SendTextCallOffset 0x78BC1D30 - 0x786A0000
#define DeleteTextCacheCallOffset 0x78757780 - 0x786A0000
BOOL SendText(const wchar_t *wsWxId, const wchar_t *wsTextMsg)
{
    WxString wxWxid(wsWxId);
    WxString wxTextMsg(wsTextMsg);
    wchar_t **pWxmsg = &wxTextMsg.buffer;
    char buffer[0x3B0] = {0};

    WxString wxNull = {0};
    DWORD dllBaseAddress = getWeChatWinBase();
    DWORD callAddress = dllBaseAddress + SendTextCallOffset;
    DWORD DeleteTextCacheCall = dllBaseAddress + DeleteTextCacheCallOffset;
    int isSuccess = 0;
    __asm {
        pushad;
        lea eax, wxNull;
        push 0x1;
        push eax;
        mov edi, pWxmsg;
        push edi;
        lea edx, wxWxid;
        lea ecx, buffer;
        call callAddress;
        mov isSuccess,eax;
        add esp, 0xC;
        lea ecx, buffer;
        call DeleteTextCacheCall;
        popad;
    }
    return isSuccess == 1;
}

bool send_text(json &jMsg)
{
    string from = jMsg["from"].get<string>();
    string message = jMsg["message"].get<string>();
    return SendText(utf8_to_unicode(from.c_str()).c_str(), utf8_to_unicode(message.c_str()).c_str());
}

#define SendImageCall1Offset (0x7875D780 - 0x786A0000)
#define SendImageCall2Offset (0x78E11980 - 0x786A0000)
#define SendImageCall3Offset (0x78BC1640 - 0x786A0000)
#define DeleteSendImageCacheCallOffset (0x78757780 - 0x786A0000)

BOOL SendImage(const wchar_t *receiver, const wchar_t *ImagePath)
{

    DWORD WeChatWinBase = getWeChatWinBase();
    DWORD SendImageCall1 = WeChatWinBase + SendImageCall1Offset;
    DWORD SendImageCall2 = WeChatWinBase + SendImageCall2Offset;
    DWORD SendImageCall3 = WeChatWinBase + SendImageCall3Offset;
    DWORD DeleteSendImageCacheCall = WeChatWinBase + DeleteSendImageCacheCallOffset;
    char nullbuffer[0x50] = {0};
    char buffer[0x3B0] = {0};
    WxString pReceiver(receiver);
    WxString pImagePath(ImagePath);
    WxString nullStruct = {0};
    DWORD tempeax = 0;
    int isSuccess = 0;
    __asm {
		pushad;
		call SendImageCall1;
		sub esp, 0x14;
		mov tempeax, eax;
		lea eax, nullStruct;
		mov ecx, esp;
		lea edi, pImagePath;
		push eax;
		call SendImageCall2;
		mov ecx, dword ptr [tempeax] ;
		lea eax, pReceiver;
		push edi;
		push eax;
		lea eax, buffer;
		push eax;
		call SendImageCall3;
		mov isSuccess,eax;
		lea ecx, buffer;
		call DeleteSendImageCacheCall;
		popad;
    }
    return isSuccess;
}

bool send_img(json &jMsg)
{
    string from = jMsg["from"].get<string>();
    string path = jMsg["message"].get<string>();
    return SendImage(utf8_to_unicode(from.c_str()).c_str(), utf8_to_unicode(path.c_str()).c_str());
}