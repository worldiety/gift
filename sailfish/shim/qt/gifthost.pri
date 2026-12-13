# gifthost.pri - the Qt Quick / Silica host's sources, shared by the
# launcher (layout C, launcher.pro) and the host library (layout A,
# gifthost.pro). See ../gift_host.h for the layouts.

CONFIG += c++14 hide_symbols
QT += quick qml gui

HEADERS += $$PWD/../gift_host.h $$PWD/gifthost_p.h $$PWD/giftview.h $$PWD/imebuffer.h
SOURCES += $$PWD/gifthost.cpp $$PWD/giftview.cpp $$PWD/imebuffer.cpp
RESOURCES += $$PWD/qml.qrc
OTHER_FILES += $$PWD/qml/gift-host.qml $$PWD/qml/pages/*.qml $$PWD/qml/cover/*.qml

# The build id the host logs and shows on the info page:
#   qmake ... GIFT_BUILD_ID=0.1.0-20261202120000+gabc1234
!isEmpty(GIFT_BUILD_ID): DEFINES += GIFT_BUILD_ID=\\\"$$GIFT_BUILD_ID\\\"

# Every undefined symbol must resolve against the libraries named here.
QMAKE_LFLAGS += -Wl,--no-undefined -Wl,--as-needed
QMAKE_RPATHDIR =
