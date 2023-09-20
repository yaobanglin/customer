#include <stdio.h>
#ifndef BRIDGE_H
#define BRIDGE_H
typedef int (*_reqeust)(int event,const char* msg,int len);
typedef void (*_response)(int event,char* msg,int len);
typedef struct{
    _reqeust reqeust;
    _response response;
    unsigned long wxBaseAddress;
}wx_helper,*pwx_helper;
#ifdef __declspec
#define EXPORT __declspec(dllexport)
#else
#define EXPORT
#endif
extern pwx_helper g_pwx_helper;
EXPORT void init(pwx_helper);
int reqeust(int type,void* data,int len);
int hasWXLogin();
const char* getSelfAccount();
extern void resp(int _respType, char* _data, int len);
void test();
#endif