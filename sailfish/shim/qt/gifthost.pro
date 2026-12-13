# gifthost.pro - the host as a library, libgifthost.so, for layout A of
# gift_host.h: the Go executable loads it with dlopen. In the Sailfish OS
# build environment:
#   qmake gifthost.pro && make
# Plugin-style: no version suffix, no symlinks, no RPATH.

TEMPLATE = lib
TARGET = gifthost
CONFIG += plugin
include(gifthost.pri)

# libsailfishapp by hand: its pkg-config file adds -pie -rdynamic, which are
# for executables, not for a shared library.
INCLUDEPATH += /usr/include/sailfishapp
LIBS += -lsailfishapp

QMAKE_LFLAGS += -Wl,-soname,libgifthost.so
