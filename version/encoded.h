// pch.h: 这是预编译标头文件。
// 下方列出的文件仅编译一次，提高了将来生成的生成性能。
// 这还将影响 IntelliSense 性能，包括代码完成和许多代码浏览功能。
// 但是，如果此处列出的文件中的任何一个在生成之间有更新，它们全部都将被重新编译。
// 请勿在此处添加要频繁更新的文件，这将使得性能优势无效。

#ifndef ENCODED_H
#define ENCODED_H

#include "win.h"
#include <string>
#include <stdio.h>
#include <memory>
using namespace std;


// void Wchar_tToString(std::string& szDst, wchar_t* wchar);
// string UTF8ToGBK(const std::string& strUTF8);
string unicode_to_utf8(wchar_t* wstr);
wstring gb2312_to_unicode(const char *buffer);
wstring utf8_to_unicode(const char *buffer);
#endif //PCH_H
