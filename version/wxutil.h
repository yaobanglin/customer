#ifndef WXUTIL_H
#define WXUTIL_H
#include <string>
#include "win.h"
using namespace std;
DWORD getWeChatWinBase();
BOOL isWxLogin();
BOOL isWxVersionValid();
string getSelfWxid();
BOOL isProcessWeChat();
string wxVersion();
BOOL logout();
// string getSelfInfo(); 
int getSelfInfo(int event, char *data, int len);
#endif