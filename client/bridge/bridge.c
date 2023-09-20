#include "bridge.h"
#include <string.h>
int test_reqeust(int type, const char *data, int len);
pwx_helper g_pwx_helper = NULL;
void init(pwx_helper p)
{
    g_pwx_helper = p;
    g_pwx_helper->response = resp;
}

int reqeust(int event, void *data, int len)
{
    if (g_pwx_helper != NULL && g_pwx_helper->reqeust != NULL)
    {
        return g_pwx_helper->reqeust(event, (const char *)data, len);
    }
    return -1;
}

int hasWXLogin()
{
    if (g_pwx_helper == NULL)
    {
        return 0;
    }
    return *(unsigned long*)(g_pwx_helper->wxBaseAddress + 0x2366538);
}

const char* getSelfAccount() {
    static char wxid[64] = {'\0',};
    if ( g_pwx_helper == NULL || hasWXLogin() == 0 ) {
       return NULL;
    }
    long addr = g_pwx_helper->wxBaseAddress  + 0x236607C;
    int len =  *(int *)(addr + 0x10);
    char *pwxid = (char *)addr;
	if (*(unsigned long *)(addr + 0x14) != 0xF)
	{
        pwxid = (char *)(*(unsigned long *)addr);
	}
    strncpy((char *)wxid,pwxid,len);
    wxid[len] = '\0';
    return wxid;
}

wx_helper g_wx_helper;
void test()
{
    g_wx_helper.reqeust = test_reqeust;
    init(&g_wx_helper);
    // char *data = "{\"is_send\":0,\"message\":\"+AE 100*6.21\",\"msgid\":5115630669621378707,\"self\":\"yaobanglin\",\"from\":\"34586886972@chatroom\",\"timestamp\":1691572937,\"type\":1,\"sender\":\"wxid_1866738667511\"}";
    char *data = "{\"is_send\":0,\"message\":\"/set 1\",\"msgid\":5115630669621378707,\"self\":\"yaobanglin\",\"from\":\"34586886972@chatroom\",\"timestamp\":1691572937,\"type\":1,\"sender\":\"wxid_1866738667511\"}";
    resp(3, (void *)data, strlen(data));
}

int test_reqeust(int type, const char *data, int len)
{
    printf("%d %s %d", type, data, len);
    return 1;
}