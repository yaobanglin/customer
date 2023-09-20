#include "wxhelper.h"
#include "hook.h"
#include "wxutil.h"
#include "send_msg.h"
#include "event.h"
#include "friends.h"
#include "msg_clear.h"
#include "chatroom.h"
#include <map>
using namespace std;
HMODULE h_wxhelper = NULL;
typedef map<int,std::function<int(int,char *,int)>> event_map;
event_map g_events;
wx_helper g_wx_helper = {
    0x00,
};
typedef void (*_init)(pwx_helper);

void responseJson(int event, json &_json)
{
    string str = _json.dump();
    response(event, (char *)str.c_str(), str.length());
}

void response(int event,const char *data, int len)
{
    g_wx_helper.response(event, data, len);
}

int check_env(int event, char *data, int len);
int reqeust(int event, char *data, int len)
{
    // switch (event)
    // {
    // case Event_CheckEnv:
    //     return check_env(event, data, len);
    // case Event_Hook:
    //     return hookAll();
    // case Event_Chat:
    //     return send_message(event, data, len);
    // case Event_FindFriend:
    //     return find_friend(event, data, len);
    // case Event_FriendList:
    //     return friend_list(event, data, len);
    // default:
    //     break;
    // }
    event_map::iterator it = g_events.find(event);
    if( it != g_events.end()) {
		return it->second(event,data,len);
    }
    return -1;
}

void responseInit()
{
    json jmsg;
    jmsg["wx_version"] = wxVersion();
    jmsg["wx_base_address"] = getWeChatWinBase();
	jmsg["pid"] = GetCurrentProcessId();
    responseJson(Event_Init, jmsg);
}

int check_env(int event, char *data, int len) {
    json jmsg;
    jmsg["wx_version"] = wxVersion();
    jmsg["wx_base_address"] = getWeChatWinBase();
    jmsg["is_login"] = isWxLogin();
    jmsg["self"] = getSelfWxid();
	jmsg["pid"] = GetCurrentProcessId();
    responseJson(Event_CheckEnv, jmsg);
	return 1;
}

void initEvents() {
	g_events[Event_CheckEnv] = check_env;
	g_events[Event_Hook] = [](int event, char *data, int len)->int {
		return hookAll();
	};
	g_events[Event_Chat] = send_message;
	g_events[Event_FindFriend] = find_friend;
	g_events[Event_FriendList] = friend_list;
    g_events[Event_SelfInfo] = getSelfInfo;
    g_events[Event_MsgClear] = msg_clear;
    g_events[Event_FindChatRoomMembers] = find_chatroom_members;
}

void Init(HMODULE hModule)
{
    if (isProcessWeChat() == 0)
    {
        return;
    }
    while (true)
    {
        if (getWeChatWinBase() != 0)
        {
            h_wxhelper = ::LoadLibrary(L"libclient.dll");
            if (h_wxhelper != NULL)
            {
                // MessageBoxA(NULL, "libclient.dll ok", "", 0);
                _init init = (_init)::GetProcAddress(h_wxhelper, "init");
                g_wx_helper.reqeust = (_reqeust)reqeust;
                g_wx_helper.wxBaseAddress = getWeChatWinBase();
				initEvents();
				init(&g_wx_helper);
                responseInit();
                return;
            }
        }
        Sleep(1);
    }
}