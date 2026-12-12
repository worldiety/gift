/*
 * gifthost_p.h - the host's internals shared by gifthost.cpp and
 * giftview.cpp: the program's callbacks, the rendering mode and the bridge
 * that carries the program's calls (any thread) to the GiftView (GUI thread).
 *
 * Copyright the gift authors. BSD-2-Clause.
 */
#ifndef GIFT_GIFTHOST_P_H
#define GIFT_GIFTHOST_P_H

#include <QLoggingCategory>
#include <QObject>
#include <QPointer>
#include <QRect>
#include <QString>

#include "../gift_host.h"

Q_DECLARE_LOGGING_CATEGORY(lcGift)

class GiftView;

namespace GiftHost {

// The program's callbacks; null before gift_host_run.
const gift_host_callbacks *callbacks();

// Whether the program asked for explicit rendering (any thread).
bool explicitRendering();

// Called by a GiftView on the GUI thread when it enters a window. The first
// view attaches and receives what the program asked for so far (a frame, a
// text input session); the result says whether this view is the one.
bool attach(GiftView *view);
void detach(GiftView *view);

// Takes and clears the pending frame request (GUI thread).
bool takeFrameRequest();

// Quits the event loop with status (any thread).
void quit(int status);

// Smoke test support: counts rendered frames and quits after
// GIFT_HOST_EXIT_AFTER_FRAMES of them (render thread).
void frameRendered();

} // namespace GiftHost

// Bridge lives on the GUI thread; gift_host_* functions invoke its slots
// with Qt::QueuedConnection.
class GiftHostBridge : public QObject {
    Q_OBJECT
public:
    explicit GiftHostBridge(QObject *parent = nullptr) : QObject(parent) {}
    QPointer<GiftView> view;

public slots:
    void frameRequested();
    void renderingModeChanged();
    void startTextInput(const QString &text, int selStart, int selEnd, const QRect &caret, int generation);
    void dismissTextInput();
    void applicationStateChanged(Qt::ApplicationState state);
    void grabAndQuit();
    void exitLoop(int status);
};

#endif // GIFT_GIFTHOST_P_H
