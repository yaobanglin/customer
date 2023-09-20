#ifndef WXHELPER_H
#define WXHELPER_H
#include "json.hpp"
#include "win.h"
using namespace nlohmann;
typedef int (*_reqeust)(int ,const char* ,int);
typedef void (*_response)(int , const char* ,int);
typedef struct{
    _reqeust reqeust;
    _response response;
    unsigned long wxBaseAddress;
}wx_helper,*pwx_helper;
typedef void (*_init)(pwx_helper);
void Init(HMODULE hModule);
void response(int ,const char* ,int);
void responseJson(int,json&);
#endif