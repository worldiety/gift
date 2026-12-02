/*
 * launcher.c - the headless host as an executable that loads the program's
 * library (layout C of gift_host.h), for testing a -buildmode=c-shared build
 * of the program the way the Qt launcher runs it on a device.
 *
 * Copyright the gift authors. BSD-2-Clause.
 */
#include "../gift_app_loader.h"

int main(int argc, char **argv) {
    static gift_host_callbacks cb;
    if (gift_app_load(&cb) != 0) return 1;
    return gift_host_run(argc, argv, &cb);
}
