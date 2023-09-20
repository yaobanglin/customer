#include <vector>
#include <string.h>
#include "wxdata.h"
#include "wxutil.h"
#include "wxhelper.h"
#include "encoded.h"
#include "event.h"
#include "chatroom.h"
#include "win.h"
void forEachFriendList(const std::function<bool(WxFriendStruct*)>& func);
#define GetChatRoomMemberNicknameCall1Offset 0x78F629F0 - 0x78E80000
#define GetChatRoomMemberNicknameCall2Offset 0x792C89A0 - 0x78E80000
// 获取群成员CALL1偏移
#define GetChatRoomMembersCall1Offset 0x106B6F80 - 0x10000000
// 获取群成员CALL2偏移
#define GetChatRoomMembersCall2Offset 0x100E29F0 - 0x10000000
// 获取群成员CALL3偏移
#define GetChatRoomMembersCall3Offset 0x104488C0 - 0x10000000
// 清空缓存CALL偏移
#define DeleteGetChatRoomMembersCacheCallOffset 0x106B71A0 - 0x10000000
string __stdcall find_chatroom_memberIds(const wchar_t *chatroomid);
string find_chatroom_menber_nickname(const wchar_t *chatroomid, const wchar_t *wxid);
void  splitString(const string & strSrc, const std::string& strDelims, vector<string>& strDest);
int find_chatroom_members(int event, char *data, int len) {
    json jMsg = json::parse(data, data + len, nullptr, false);
    if (jMsg.is_discarded() == true)
    {
        return -1;
    }
    string wxid = jMsg["wxid"].get<string>();
    if (wxid.length() == 0) {
        return -1;
    }
    wstring chatroomid = utf8_to_unicode(wxid.c_str());
    string memberIds = find_chatroom_memberIds(chatroomid.c_str());
    vector<string> wxids;
    splitString(memberIds,"^G",wxids);
    json members = json::array();
    for(auto &item : wxids) {
        if ( item.length() > 0 ) {
            json jitem;
            jitem["wxid"] = item;
            jitem["name"] = find_chatroom_menber_nickname(chatroomid.c_str(),utf8_to_unicode(item.c_str()).c_str());
            members.push_back(jitem);
        }
    }
    json resp;
    resp["wxid"] = wxid;
    resp["members"] = members;
    //resp["memberIds"] = memberIds;
    responseJson(Event_FindChatRoomMembers,resp);
    return 1;
}


string find_chatroom_menber_nickname(const wchar_t *chatroomid,const wchar_t *wxid) {
    DWORD WeChatWinBase = getWeChatWinBase();
    DWORD GetChatRoomMemberNicknameCall1 = WeChatWinBase + GetChatRoomMemberNicknameCall1Offset;
    DWORD GetChatRoomMemberNicknameCall2 = WeChatWinBase + GetChatRoomMemberNicknameCall2Offset;
    WxString pchatroomid(chatroomid);
    WxString pnickname(NULL);
    WxString pwxid(wxid);
    __asm {
		pushad;
		pushfd;
		call GetChatRoomMemberNicknameCall1;
		lea edx, pnickname;
		push edx;
		lea edi, pwxid;
		push edi;
		lea ecx, pchatroomid;
		push ecx;
		mov ecx, eax;
		call GetChatRoomMemberNicknameCall2;
		popfd;
		popad;
    }
    wstring nickname = L"";
    string name;
    if (pnickname.buffer)
    {
		name = unicode_to_utf8(pnickname.buffer);
    }
    else
    {
		
        forEachFriendList([&wxid,&name](WxFriendStruct* pFriend)->bool {
            WxStringW* wWxId = (WxStringW*)pFriend->wxIdAddr;
            WxStringW* wWxNumber = (WxStringW*)pFriend->wxNumberAddr;
            if (wcsncmp(wWxId->buffer, wxid, wcslen(wxid)) == 0 ||
                (wWxNumber->buffer != NULL && wcsncmp(wWxNumber->buffer, wxid, wcslen(wxid)) == 0))
            {
				name = unicode_to_utf8((wchar_t*)(*(DWORD*)(pFriend->wxNickNameAddr)));
                return false;
            }
            return true;
        });
    }
    return name;
}

string __stdcall find_chatroom_memberIds(const wchar_t *chatroomid) {
    DWORD WeChatWinBase = getWeChatWinBase();
    DWORD GetChatRoomMembersCall1 = WeChatWinBase + GetChatRoomMembersCall1Offset;
    DWORD GetChatRoomMembersCall2 = WeChatWinBase + GetChatRoomMembersCall2Offset;
    DWORD GetChatRoomMembersCall3 = WeChatWinBase + GetChatRoomMembersCall3Offset;
    DWORD DeleteGetChatRoomMembersCacheCall = WeChatWinBase + DeleteGetChatRoomMembersCacheCallOffset;
    WxString wsChatRoomId(chatroomid);
    char buffer[0x1E0] = {0};
    DWORD isSuccess = 0x0;
    DWORD DataAddr = 0x0;
    string memberIds;
    __asm {
		pushad;
		pushfd;
		lea ecx, buffer;
		mov DataAddr, ecx;
		call GetChatRoomMembersCall1;
		call GetChatRoomMembersCall2;
		lea eax, buffer;
		push eax;
		lea edi, wsChatRoomId;
		push edi;
		call GetChatRoomMembersCall3;
		mov isSuccess, eax;
		popfd;
		popad;
    }
    if (isSuccess)
    {
        memberIds = (char *)(*(DWORD *)(DataAddr + 0x1C));
    }
    __asm {
		pushad;
		pushfd;
		lea ecx, buffer;
		call DeleteGetChatRoomMembersCacheCall;
		popfd;
		popad;
    }
    return memberIds;
}

void splitString(const string& src, const string& separator, vector<string>& dest)
{
	string str = src;
	string substring;
	string::size_type start = 0, index;
	dest.clear();
	index = str.find_first_of(separator,start);
	do
	{
		if (index != string::npos)
		{    
			substring = str.substr(start,index-start );
			dest.push_back(substring);
			start =index+separator.size();
			index = str.find(separator,start);
			if (start == string::npos) break;
		}
	}while(index != string::npos);
 
	//the last part
	substring = str.substr(start);
	dest.push_back(substring);
}