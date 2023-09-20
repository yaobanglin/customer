#include "wxutil.h"
#include "wxhelper.h"
#include "win.h"
#include "sqlite3.h"
#include "event.h"
#include "encoded.h"
#include <string.h>
#define SqlHandleMSGOffset 0x239FF68

typedef int (*sqlite3_callback)(
    void *,
    int,
    char **,
    char **);

typedef int(__cdecl *Sqlite3_exec)(
    DWORD,            /* The database on which the SQL executes */
    const char *,     /* The SQL to be executed */
    sqlite3_callback, /* Invoke this callback routine */
    void *,           /* First argument to xCallback() */
    char **           /* Write error messages here */
);


int selectdbinfo(void *data, int argc, char **argv, char **azColName) {
    json* p = ( json* )data;
    json item;
    for (int i = 0; i < argc; i++)
    {
         if (argv[i]) {
            item[azColName[i]] = argv[i];
         }
         else {
            item[azColName[i]] = "";
         }
    }
    p->push_back(item);
    return 0;
}

int msg_clear(int event, char *data, int len) {
    json jMsg = json::parse(data, data + len, nullptr, false);
    if (jMsg.is_discarded() == true)
    {
        return -1;
    }
    string sql = jMsg["sql"].get<string>();
    DWORD SqlHandleMSGAddr = *(DWORD *)(getWeChatWinBase() + SqlHandleMSGOffset);
    int msgdb_count = *(int *)(SqlHandleMSGAddr + 0x4);
    DWORD MsgdwHandle = *(DWORD *)(SqlHandleMSGAddr + 0x1C);
    DWORD dwHandle = 0x0;
    Sqlite3_exec p_Sqlite3_exec = (Sqlite3_exec)(getWeChatWinBase() + 0x141BDF0);
    char *errmsg = NULL;
    json item;
    for (int i = 0; i < msgdb_count; i++)
    {
        for (int j = 0; j < 4; j++)
        {
            dwHandle = *(DWORD *)(MsgdwHandle + 0x14 + j * 4);
            if( wcsncmp((wchar_t *)(*(DWORD *)(dwHandle + 0x64)),L"MSG",3) == 0 ) {
                int status = p_Sqlite3_exec(*(DWORD *)(dwHandle + 0x3C), sql.c_str(),NULL,NULL, &errmsg);
                if (status != SQLITE_OK) {
                }
            }
        }
        MsgdwHandle += 0x68;
    }
    return 1;
}