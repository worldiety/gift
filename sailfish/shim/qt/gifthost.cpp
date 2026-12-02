/*
 * gifthost.cpp - the Qt Quick / Silica host of a gift program on Sailfish OS:
 * gift_host.h implemented on libsailfishapp. Built into the application's
 * executable with launcher.cpp (layout C) or as libgifthost.so (layout A).
 *
 * gift_host_run creates the Sailfish application and its QQuickView (through
 * libsailfishapp, so that the booster-less start, the Silica theme and the
 * Sailjail application identity are as for any Sailfish app), registers the
 * GiftView item, loads the QML and runs the event loop on the main thread the
 * program handed over. The QML is a Silica ApplicationWindow whose page holds
 * a GiftView; see qml/.
 *
 * The program's calls arrive on any thread (the render thread inside render,
 * the program's update goroutine, ...). They never touch Qt objects directly:
 * they record their effect and post a queued call to GiftHostBridge on the
 * GUI thread, which forwards it to the attached GiftView. Calls made before
 * the bridge exists (before gift_host_run) are kept and applied when the view
 * attaches.
 *
 * Environment (diagnostics and tests; none is needed on a device):
 *   GIFT_HOST_QML                main QML file or URL instead of the installed
 *                                /usr/share/<app>/qml/<app>.qml or the built-in one
 *   GIFT_SCALE                   physical pixels per gift logical pixel
 *   GIFT_HOST_MIRROR=0           do not mirror the view vertically (mirroring
 *                                is on by default, see GiftView)
 *   GIFT_HOST_GLES=2             do not ask for an OpenGL ES 3.0 context
 *   GIFT_HOST_ASSUME_ACTIVE=1    render continuously although the application
 *                                is not active (no compositor focus in tests)
 *   GIFT_HOST_EXIT_AFTER_FRAMES  quit after this many frames ...
 *   GIFT_HOST_GRAB               ... and save the window to this PNG first
 *   GIFT_HOST_EXIT_AFTER_MS      quit after this many milliseconds
 *   QT_LOGGING_RULES="gift.host.debug=true"  log touches, keys, IME and keyboard
 *
 * The window keeps its GL context and scene graph while it is hidden
 * (persistent), as gift_host.h requires; the log says so at start and
 * whenever the application becomes inactive.
 *
 * Copyright the gift authors. BSD-2-Clause.
 */
#include <QFileInfo>
#include <QGuiApplication>
#include <QImage>
#include <QMutex>
#include <QQmlContext>
#include <QQmlEngine>
#include <QQuickView>
#include <QScreen>
#include <QSurfaceFormat>
#include <QTimer>

#include <sailfishapp.h>

#include <atomic>

#include "gifthost_p.h"
#include "giftview.h"

Q_LOGGING_CATEGORY(lcGift, "gift.host", QtInfoMsg)

// The build, for test reports (build-rpm.sh passes the package's release).
#ifndef GIFT_BUILD_ID
#define GIFT_BUILD_ID "dev"
#endif

#define GIFT_EXPORT extern "C" __attribute__((visibility("default")))

namespace {

const gift_host_callbacks *g_cb = nullptr;
std::atomic<bool> g_explicit{false};
std::atomic<bool> g_frameRequested{false};
std::atomic<int> g_framesLeft{-1};
std::atomic<bool> g_quitting{false};

// Guards g_bridge's publication and g_pending, so that a call either reaches
// the bridge or is kept for the view, never neither.
QMutex g_mutex;
GiftHostBridge *g_bridge = nullptr;

struct PendingTextInput {
    bool set = false; // something to apply
    bool active = false;
    QString text;
    int selStart = 0, selEnd = 0;
    QRect caret;
    int generation = 0;
};
PendingTextInput g_pending;

QQuickView *g_view = nullptr; // GUI thread

QUrl mainQml() {
    const QByteArray env = qgetenv("GIFT_HOST_QML");
    if (!env.isEmpty()) return QUrl::fromUserInput(QString::fromLocal8Bit(env), QStringLiteral("."));
    // An application may install its own QML, the Sailfish way, as
    // /usr/share/<app>/qml/<app>.qml; the host's built-in QML is the fallback.
    const QUrl installed = SailfishApp::pathToMainQml();
    if (installed.isLocalFile() && QFileInfo(installed.toLocalFile()).isFile()) return installed;
    return QUrl(QStringLiteral("qrc:/gift/qml/gift-host.qml"));
}

} // namespace

/* ---- internals shared with GiftView ------------------------------------------ */

namespace GiftHost {

const gift_host_callbacks *callbacks() { return g_cb; }

bool explicitRendering() { return g_explicit.load(); }

bool takeFrameRequest() { return g_frameRequested.exchange(false); }

bool attach(GiftView *view) {
    if (!g_bridge || (g_bridge->view && g_bridge->view != view)) return false;
    g_bridge->view = view;
    PendingTextInput p;
    {
        QMutexLocker lock(&g_mutex);
        p = g_pending;
        g_pending = PendingTextInput();
    }
    if (p.set) {
        if (p.active)
            view->startTextInput(p.text, p.selStart, p.selEnd, p.caret, p.generation);
        else
            view->dismissTextInput();
    }
    return true;
}

void detach(GiftView *view) {
    if (g_bridge && g_bridge->view == view) g_bridge->view = nullptr;
}

void quit(int status) {
    if (g_quitting.exchange(true)) return;
    QMutexLocker lock(&g_mutex);
    if (g_bridge) QMetaObject::invokeMethod(g_bridge, "exitLoop", Qt::QueuedConnection, Q_ARG(int, status));
}

void frameRendered() {
    int left = g_framesLeft.load();
    if (left <= 0) return;
    if (g_framesLeft.fetch_sub(1) == 1) {
        QMutexLocker lock(&g_mutex);
        if (g_bridge) QMetaObject::invokeMethod(g_bridge, "grabAndQuit", Qt::QueuedConnection);
    }
}

} // namespace GiftHost

/* ---- the bridge (GUI thread) ---------------------------------------------------- */

void GiftHostBridge::frameRequested() {
    if (view) view->onFrameRequested();
}

void GiftHostBridge::renderingModeChanged() {
    if (view) view->onRenderingModeChanged();
}

void GiftHostBridge::startTextInput(const QString &text, int selStart, int selEnd, const QRect &caret,
                                    int generation) {
    if (view) {
        view->startTextInput(text, selStart, selEnd, caret, generation);
        return;
    }
    QMutexLocker lock(&g_mutex);
    g_pending = {true, true, text, selStart, selEnd, caret, generation};
}

void GiftHostBridge::dismissTextInput() {
    if (view) {
        view->dismissTextInput();
        return;
    }
    QMutexLocker lock(&g_mutex);
    g_pending = PendingTextInput();
    g_pending.set = true;
}

void GiftHostBridge::applicationStateChanged(Qt::ApplicationState state) {
    // The program starts as active (gift_host.h). Until the application was
    // active once, an inactive state is the start-up's and not reported.
    static int reported = -1;
    const int active = state == Qt::ApplicationActive ? 1 : 0;
    qCInfo(lcGift) << "application state" << state;
    if (reported == -1 && !active) return;
    if (active != reported) {
        reported = active;
        g_cb->lifecycle(active);
    }
    if (view) view->onApplicationActiveChanged(active);
}

void GiftHostBridge::exitLoop(int status) { QCoreApplication::exit(status); }

void GiftHostBridge::grabAndQuit() {
    const QByteArray path = qgetenv("GIFT_HOST_GRAB");
    if (!path.isEmpty() && g_view) {
        const QImage img = g_view->grabWindow();
        qCInfo(lcGift) << "grabbed the window" << img.size() << "->" << path << (img.save(QString::fromLocal8Bit(path)) ? "saved" : "NOT saved");
    }
    qCInfo(lcGift) << "smoke test: quitting after the requested frames";
    GiftHost::quit(0);
}

/* ---- gift_host.h ---------------------------------------------------------------------- */

GIFT_EXPORT void gift_host_request_frame(void) {
    if (g_frameRequested.exchange(true)) return; // one is on its way
    QMutexLocker lock(&g_mutex);
    if (g_bridge) QMetaObject::invokeMethod(g_bridge, "frameRequested", Qt::QueuedConnection);
}

GIFT_EXPORT void gift_host_set_explicit_rendering(int32_t explicit_rendering) {
    g_explicit.store(explicit_rendering != 0);
    QMutexLocker lock(&g_mutex);
    if (g_bridge) QMetaObject::invokeMethod(g_bridge, "renderingModeChanged", Qt::QueuedConnection);
}

GIFT_EXPORT void gift_host_start_text_input(const char *text, int32_t text_len, int32_t selection_start,
                                            int32_t selection_end, int32_t caret_x, int32_t caret_y,
                                            int32_t caret_width, int32_t caret_height, int32_t generation) {
    // The length, not a terminator: the text may hold U+0000.
    const QString t = text && text_len > 0 ? QString::fromUtf8(text, text_len) : QString();
    const QRect caret(caret_x, caret_y, caret_width, caret_height);
    QMutexLocker lock(&g_mutex);
    if (g_bridge) {
        QMetaObject::invokeMethod(g_bridge, "startTextInput", Qt::QueuedConnection, Q_ARG(QString, t),
                                  Q_ARG(int, selection_start), Q_ARG(int, selection_end), Q_ARG(QRect, caret),
                                  Q_ARG(int, generation));
    } else {
        g_pending = {true, true, t, selection_start, selection_end, caret, generation};
    }
}

GIFT_EXPORT void gift_host_dismiss_text_input(void) {
    QMutexLocker lock(&g_mutex);
    if (g_bridge) {
        QMetaObject::invokeMethod(g_bridge, "dismissTextInput", Qt::QueuedConnection);
    } else {
        g_pending = PendingTextInput();
        g_pending.set = true;
    }
}

GIFT_EXPORT int32_t gift_host_run(int32_t argc, char **argv, const gift_host_callbacks *cb) {
    if (!cb || cb->abi_version != GIFT_HOST_ABI_VERSION || cb->size < sizeof(gift_host_callbacks)) {
        fprintf(stderr, "[gift.host] ABI mismatch: program %u/%u bytes, host %u/%zu bytes\n",
                cb ? cb->abi_version : 0, cb ? cb->size : 0, GIFT_HOST_ABI_VERSION, sizeof(gift_host_callbacks));
        return 70;
    }
    g_cb = cb;

    // QGuiApplication keeps a reference to argc for its lifetime.
    static int qargc;
    qargc = argc;
    QScopedPointer<QGuiApplication> app(SailfishApp::application(qargc, argv));
    qCInfo(lcGift) << "gift host on Qt" << qVersion() << "platform" << QGuiApplication::platformName()
                   << "application" << QCoreApplication::applicationName() << "build" << GIFT_BUILD_ID;

    // gift's renderer (Ebitengine) compiles GLSL ES 3.00 shaders.
    if (qgetenv("GIFT_HOST_GLES") != "2") {
        QSurfaceFormat format = QSurfaceFormat::defaultFormat();
        format.setRenderableType(QSurfaceFormat::OpenGLES);
        format.setVersion(3, 0);
        QSurfaceFormat::setDefaultFormat(format);
    }

    qmlRegisterType<GiftView>("Gift", 1, 0, "GiftView");

    // The bridge is never deleted: the program may call in until the process
    // ends, also after gift_host_run returned.
    GiftHostBridge *bridge = new GiftHostBridge;
    {
        QMutexLocker lock(&g_mutex);
        g_bridge = bridge;
    }
    QObject::connect(app.data(), &QGuiApplication::applicationStateChanged, bridge,
                     &GiftHostBridge::applicationStateChanged);
    if (g_frameRequested.load()) QMetaObject::invokeMethod(bridge, "frameRequested", Qt::QueuedConnection);

    if (QScreen *screen = QGuiApplication::primaryScreen())
        qCInfo(lcGift) << "screen" << screen->size() << "physical dpi" << screen->physicalDotsPerInch()
                       << "device pixel ratio" << screen->devicePixelRatio();

    QScopedPointer<QQuickView> view(SailfishApp::createView());
    g_view = view.data();
    if (qgetenv("GIFT_HOST_GLES") != "2") {
        QSurfaceFormat format = view->format();
        format.setRenderableType(QSurfaceFormat::OpenGLES);
        format.setVersion(3, 0);
        view->setFormat(format);
    }
    QObject::connect(view.data(), &QQuickWindow::sceneGraphError,
                     [](QQuickWindow::SceneGraphError error, const QString &message) {
                         qCCritical(lcGift) << "scene graph error" << error << message;
                         GiftHost::quit(1);
                     });

    view->rootContext()->setContextProperty(QStringLiteral("giftBuild"), QStringLiteral(GIFT_BUILD_ID));

    const QUrl source = mainQml();
    qCInfo(lcGift) << "loading" << source;
    view->setSource(source);
    if (view->status() == QQuickView::Error) {
        for (const QQmlError &e : view->errors()) qCCritical(lcGift).noquote() << e.toString();
        return 1;
    }
    // Keep the GL context and the scene graph while the window is hidden
    // (minimised to a cover, screen off): Qt Quick's default, which Silica
    // keeps, drops both, and the program cannot survive a new context
    // (gift_host.h, "GL context"). Set after the QML, which may set them
    // too (Silica's ApplicationWindow._persistentOpenGLContext).
    view->setPersistentOpenGLContext(true);
    view->setPersistentSceneGraph(true);
    qCInfo(lcGift) << "persistent GL context" << view->isPersistentOpenGLContext() << "and scene graph"
                   << view->isPersistentSceneGraph();
    view->show();

    bool ok = false;
    const int frames = qEnvironmentVariableIntValue("GIFT_HOST_EXIT_AFTER_FRAMES", &ok);
    if (ok && frames > 0) g_framesLeft.store(frames);
    const int ms = qEnvironmentVariableIntValue("GIFT_HOST_EXIT_AFTER_MS", &ok);
    if (ok && ms > 0) QTimer::singleShot(ms, bridge, SLOT(grabAndQuit()));

    const int status = app->exec();
    qCInfo(lcGift) << "event loop ended with" << status;

    {
        QMutexLocker lock(&g_mutex);
        g_bridge = nullptr; // later calls are kept and dropped with the process
    }
    g_view = nullptr;
    view.reset();
    return status;
}
