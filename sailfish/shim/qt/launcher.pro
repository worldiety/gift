# launcher.pro - the host as the application's executable, for layout C of
# gift_host.h: /usr/bin/<app> loads the Go program's library libgiftapp.so
# from /usr/share/<app>/lib. In the Sailfish OS build environment:
#   qmake launcher.pro [GIFT_APP_NAME=harbour-giftdemo] && make
# As any Sailfish application: a PIE exporting main (libsailfishapp's
# pkg-config flags), so that the booster can load it.

TEMPLATE = app
isEmpty(GIFT_APP_NAME): GIFT_APP_NAME = harbour-giftdemo
TARGET = $$GIFT_APP_NAME
include(gifthost.pri)

CONFIG += link_pkgconfig
PKGCONFIG += sailfishapp
LIBS += -ldl

SOURCES += $$PWD/launcher.cpp
HEADERS += $$PWD/../gift_app_loader.h

# The private library directory, as Harbour allows it: an RPATH (not a
# RUNPATH, which the validator does not read) of $ORIGIN/../share/<app>/lib.
# The loader finds libgiftapp.so through it.
QMAKE_LFLAGS += -Wl,--disable-new-dtags -Wl,-rpath,\'\$\$ORIGIN/../share/$${GIFT_APP_NAME}/lib\'
