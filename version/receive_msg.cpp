#include "hook.h"
#include "wxhelper.h"
#include "wxutil.h"
#include "encoded.h"
#include "event.h"

#define ReceiveMessageHookOffset 0x655F0F4C - 0x650A0000
#define ReceiveMessageNextCallOffset 0x65B36350 - 0x650A0000
BOOL ReceiveMessageHooked = false;
char OldReceiveMessageAsmCode[5] = {0};
DWORD ReceiveMessageHookAddress = getWeChatWinBase() + ReceiveMessageHookOffset;
DWORD ReceiveMessageNextCall = getWeChatWinBase() + ReceiveMessageNextCallOffset;
DWORD ReceiveMessageJmpBackAddress = ReceiveMessageHookAddress + 0x5;


VOID ReceiveMessage(DWORD messageAddr) {
	DWORD isSendMessage = *(DWORD *)(messageAddr + 0x3C);
	DWORD messagetype = *(DWORD *)(messageAddr + 0x38);
	unsigned long long msgid = *(unsigned long long *)(messageAddr + 0x30);
	wchar_t *sender = (wchar_t *)(*(DWORD *)(messageAddr + 0x48));
	wchar_t *wxid = sender;
	if( *(DWORD *)(messageAddr + 0x170 + 0x4) > 0 ) {
		wxid = (wchar_t *)(*(DWORD *)(messageAddr + 0x170));
	}
	wchar_t *message = (wchar_t *)(*(DWORD *)(messageAddr + 0x70));
	json jmsg;
	jmsg["msgid"] = msgid;
	jmsg["type"] = messagetype;
	jmsg["self"] = getSelfWxid();
	jmsg["is_send"] = isSendMessage;
	jmsg["from"] = unicode_to_utf8(sender);
	jmsg["sender"] = unicode_to_utf8(wxid);
	if (isSendMessage)
	{
		jmsg["sender"] = getSelfWxid();
	}
	jmsg["timestamp"] = *(DWORD *)(messageAddr + 0x44);
	jmsg["message"] = unicode_to_utf8(message);
	responseJson(Event_Chat, jmsg);

}

void OnReceiveMessage(DWORD messagesAddr)
{
	DWORD *messages = (DWORD *)messagesAddr;
	for (DWORD messageAddr = messages[0]; messageAddr < messages[1]; messageAddr += 0x298)
	{
		ReceiveMessage(messageAddr);
	}
}

_declspec(naked) void dealReceiveMessage()
{
	__asm {
		pushad;
		pushfd;
		push edi;
		call OnReceiveMessage;
		add esp, 0x4;
		popfd;
		popad;
		call ReceiveMessageNextCall;
		jmp ReceiveMessageJmpBackAddress;
	}
}

VOID HookReceiveMessage()
{
	if (ReceiveMessageHooked)
		return;
	ReceiveMessageHookAddress = getWeChatWinBase() + ReceiveMessageHookOffset;
	ReceiveMessageNextCall = getWeChatWinBase() + ReceiveMessageNextCallOffset;
	ReceiveMessageJmpBackAddress = ReceiveMessageHookAddress + 0x5;
	json jmsg;
	jmsg["hook_address"] = ReceiveMessageHookAddress;
	jmsg["next_call_address"] = ReceiveMessageNextCall;
	jmsg["receive_message_address"] = (DWORD)dealReceiveMessage;
	jmsg["base_address"] = getWeChatWinBase();
	string str = jmsg.dump();
	response(2, (char *)str.c_str(), str.length());
	HookAnyAddress(ReceiveMessageHookAddress, (LPVOID)dealReceiveMessage, OldReceiveMessageAsmCode);
	ReceiveMessageHooked = TRUE;
}

VOID UnHookReceiveMessage()
{
	if (!ReceiveMessageHooked)
		return;
	UnHookAnyAddress(ReceiveMessageHookAddress, OldReceiveMessageAsmCode);
	ReceiveMessageHooked = FALSE;
}