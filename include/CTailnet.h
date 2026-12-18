#pragma once
#include <stdlib.h>
char * _Nonnull TailnetCall(const char * _Nonnull directory, const char * _Nonnull hostname,
                           const char * _Nonnull service, const char * _Nonnull peer, unsigned short port,
                           const char * _Nonnull path, const char * _Nonnull operation, const char * _Nonnull body);
