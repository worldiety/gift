/*
 * launcher.cpp - main of a gift application on Sailfish OS in layout C (see
 * gift_host.h): this executable is /usr/bin/<app>, a Qt program like any
 * Sailfish application (the booster may load it and call main), and the
 * gift program is the Go library it loads, /usr/share/<app>/lib/libgiftapp.so.
 *
 * Copyright the gift authors. BSD-2-Clause.
 */
#include <QtGlobal>

#include "../gift_app_loader.h"

Q_DECL_EXPORT int main(int argc, char *argv[]) {
    static gift_host_callbacks cb; // gift_host_run may keep the pointer
    if (gift_app_load(&cb) != 0) return 1;
    return gift_host_run(argc, argv, &cb);
}
