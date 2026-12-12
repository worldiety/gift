/*
 * giftview.cpp - see giftview.h.
 *
 * Threads: GiftView itself lives on the GUI thread, where its events, its
 * input method session and the program's layout/touch/text callbacks run.
 * GiftRenderer lives on the scene graph's render thread (QSGRenderThread on
 * a device), where init_gl and render run. The two share only RenderShared,
 * which the renderer holds by a shared pointer: in Qt 5.6 the renderer can
 * outlive its item by a frame.
 *
 * Copyright the gift authors. BSD-2-Clause.
 */
#include "giftview.h"

#include <QGuiApplication>
#include <QInputMethod>
#include <QInputMethodEvent>
#include <QMutex>
#include <QKeyEvent>
#include <QMouseEvent>
#include <QOpenGLContext>
#include <QOpenGLFramebufferObject>
#include <QOpenGLFunctions>
#include <QQuickWindow>
#include <QSharedPointer>
#include <QTouchEvent>

#include <sys/syscall.h>
#include <unistd.h>

#include <atomic>

#include "gifthost_p.h"

namespace {

// The id under which mouse input (the SDK emulator, a desktop session)
// reaches the program; touch ids are small and never collide with it.
const int kMouseTouchId = 0x40000000;

long currentTid() { return static_cast<long>(syscall(SYS_gettid)); }

qreal envScale() {
    static const qreal s = qgetenv("GIFT_SCALE").toDouble();
    return s;
}

} // namespace

/* ---- render thread --------------------------------------------------------- */

// What GiftView and its renderer share.
struct RenderShared {
    std::atomic<bool> attached{false};
    std::atomic<bool> continuous{false};
    std::atomic<int> frames{0};
    std::atomic<qint64> renderNanos{0};
    QMutex mutex;
    QString glInfo;
};

namespace {

// The context the program initialised its GL state on, and the OS thread it
// last rendered on. Render thread only; a new context means init_gl again (see
// gift_host.h, "GL context"), a new thread with the same context does not. The
// context's aboutToBeDestroyed clears s_context, so a new context at the
// address of a destroyed one is still recognised as new.
QOpenGLContext *s_context = nullptr;
long s_contextTid = 0;

// The program ended or failed: nothing is rendered any more.
std::atomic<bool> s_stopped{false};

// The gift_host.h key of a Qt key, 0 for none.
int giftKeyOf(int qtKey) {
    switch (qtKey) {
    case Qt::Key_Return:
    case Qt::Key_Enter: return GIFT_KEY_ENTER;
    case Qt::Key_Backspace: return GIFT_KEY_BACKSPACE;
    case Qt::Key_Delete: return GIFT_KEY_DELETE;
    case Qt::Key_Tab: return GIFT_KEY_TAB;
    case Qt::Key_Escape: return GIFT_KEY_ESCAPE;
    case Qt::Key_Left: return GIFT_KEY_LEFT;
    case Qt::Key_Right: return GIFT_KEY_RIGHT;
    case Qt::Key_Up: return GIFT_KEY_UP;
    case Qt::Key_Down: return GIFT_KEY_DOWN;
    case Qt::Key_Home: return GIFT_KEY_HOME;
    case Qt::Key_End: return GIFT_KEY_END;
    case Qt::Key_PageUp: return GIFT_KEY_PAGE_UP;
    case Qt::Key_PageDown: return GIFT_KEY_PAGE_DOWN;
    case Qt::Key_Space: return GIFT_KEY_SPACE;
    default: return 0;
    }
}

} // namespace

class GiftRenderer : public QQuickFramebufferObject::Renderer {
public:
    explicit GiftRenderer(QSharedPointer<RenderShared> shared) : m_shared(std::move(shared)) {}

    QOpenGLFramebufferObject *createFramebufferObject(const QSize &size) override {
        // Depth and stencil as a window surface would have them; the
        // program's own render targets do not depend on it.
        QOpenGLFramebufferObjectFormat format;
        format.setAttachment(QOpenGLFramebufferObject::CombinedDepthStencil);
        qCDebug(lcGift) << "framebuffer object" << size;
        return new QOpenGLFramebufferObject(size, format);
    }

    void synchronize(QQuickFramebufferObject *item) override { m_window = item->window(); }

    void render() override {
        QOpenGLContext *ctx = QOpenGLContext::currentContext();
        QOpenGLFramebufferObject *fbo = framebufferObject();
        QOpenGLFunctions *gl = ctx->functions();
        const gift_host_callbacks *cb = GiftHost::callbacks();

        if (!cb || !m_shared->attached.load() || s_stopped.load()) {
            // A view the program does not draw: leave it black.
            gl->glClearColor(0, 0, 0, 1);
            gl->glClear(GL_COLOR_BUFFER_BIT);
            return;
        }

        const long tid = currentTid();
        if (ctx != s_context) {
            if (!initGL(ctx, tid, cb)) {
                s_stopped.store(true);
                GiftHost::quit(1);
                return;
            }
        } else if (tid != s_contextTid) {
            // Qt restarted its render thread but kept the context: the
            // program's objects live on (gift_host.h, "GL context").
            qCInfo(lcGift) << "the GL context moved to render thread" << tid << "- no init_gl";
            s_contextTid = tid;
        }

        // Hand the program a context in the default state (gift_host.h, "GL
        // state"). resetOpenGLState may unbind the FBO, so bind it again.
        if (m_window) m_window->resetOpenGLState();
        fbo->bind();
        gl->glViewport(0, 0, fbo->width(), fbo->height());
        gl->glDisable(GL_CULL_FACE);
        gl->glPixelStorei(GL_PACK_ALIGNMENT, 4);
        gl->glPixelStorei(GL_UNPACK_ALIGNMENT, 4);

        QElapsedTimer timer;
        timer.start();
        const int32_t r = cb->render(fbo->width(), fbo->height());
        const qint64 ns = timer.nsecsElapsed();

        // The state is the program's now; give Qt its own back.
        if (m_window) m_window->resetOpenGLState();
        fbo->bind();

        if (r != GIFT_RENDER_OK) {
            s_stopped.store(true);
            if (r == GIFT_RENDER_ENDED) {
                qCInfo(lcGift) << "the program ended - quitting";
                GiftHost::quit(0);
            } else {
                qCWarning(lcGift) << "the program's render returned" << r << "- quitting";
                GiftHost::quit(1);
            }
            return;
        }

        m_shared->frames.fetch_add(1);
        m_shared->renderNanos.fetch_add(ns);
        GiftHost::frameRendered();

        // Continuous rendering: render again at the next vsync. On demand,
        // GiftView::update() is called for requested frames and for input.
        if (m_shared->continuous.load()) update();
    }

private:
    bool initGL(QOpenGLContext *ctx, long tid, const gift_host_callbacks *cb) {
        const bool replaced = s_contextTid != 0;
        QOpenGLFunctions *gl = ctx->functions();
        const QString info = QStringLiteral("%1 | %2 | %3")
                                 .arg(QString::fromLatin1(reinterpret_cast<const char *>(gl->glGetString(GL_VERSION))),
                                      QString::fromLatin1(reinterpret_cast<const char *>(gl->glGetString(GL_RENDERER))),
                                      QString::number(tid));
        if (replaced)
            qCCritical(lcGift).noquote() << "the GL context was replaced although the window keeps it "
                                            "(persistent): the program loses its textures and cannot go on";
        qCInfo(lcGift).noquote() << (replaced ? "init_gl on the new context:" : "init_gl:") << "GL" << info
                                 << "(version | renderer | thread)";
        {
            QMutexLocker lock(&m_shared->mutex);
            m_shared->glInfo = info;
        }
        s_context = ctx;
        s_contextTid = tid;
        QObject::connect(ctx, &QOpenGLContext::aboutToBeDestroyed, [ctx]() {
            if (s_context == ctx) s_context = nullptr;
        });

        if (m_window) m_window->resetOpenGLState();
        const int32_t r = cb->init_gl();
        if (m_window) m_window->resetOpenGLState();
        if (r != 0) {
            qCCritical(lcGift) << "the program's init_gl failed:" << r;
            return false;
        }
        return true;
    }

    QSharedPointer<RenderShared> m_shared;
    QQuickWindow *m_window = nullptr;
};

/* ---- GUI thread ------------------------------------------------------------- */

GiftView::GiftView(QQuickItem *parent)
    : QQuickFramebufferObject(parent), m_shared(QSharedPointer<RenderShared>::create()) {
    setAcceptedMouseButtons(Qt::LeftButton);
    setFlag(ItemAcceptsInputMethod, false);
    setTextureFollowsItemSize(true);
    // Ebitengine draws its screen the way a window framebuffer expects it,
    // flipping y itself. QQuickFramebufferObject already shows an FBO's
    // bottom-left origin at the bottom, so without mirroring the two flips
    // add up and gift appears upside down (confirmed on a Jolla Phone,
    // Mali-G610, Sailfish OS 5.1). GIFT_HOST_MIRROR=0 turns it off.
    setMirrorVertically(qgetenv("GIFT_HOST_MIRROR") != "0");

    // The user swiping the keyboard down ends the session. The keyboard also
    // hides for a moment when the orientation changes, hence the grace
    // period, which an orientation transition (Silica's takes 300 ms and more)
    // and the size changes of a rotation prolong.
    m_kbHiddenTimer.setSingleShot(true);
    m_kbHiddenTimer.setInterval(300);
    connect(&m_kbHiddenTimer, &QTimer::timeout, this, [this]() {
        if (!m_imeActive || QGuiApplication::inputMethod()->isVisible()) return;
        if (m_orientationChanging) {
            m_kbHiddenTimer.start(); // again once the transition is over
            return;
        }
        endTextInputByUser();
    });

    QInputMethod *im = QGuiApplication::inputMethod();
    connect(im, &QInputMethod::visibleChanged, this, [this, im]() {
        qCDebug(lcGift) << "keyboard visible:" << im->isVisible();
        if (!im->isVisible() && m_imeActive && !m_imeDismissing) m_kbHiddenTimer.start();
        if (im->isVisible()) m_kbHiddenTimer.stop();
        updateKeyboard();
    });
    connect(im, &QInputMethod::keyboardRectangleChanged, this, &GiftView::updateKeyboard);

    m_statsTimer.setInterval(1000);
    connect(&m_statsTimer, &QTimer::timeout, this, &GiftView::updateStats);
    m_statsTimer.start();
    m_statsClock.start();
}

GiftView::~GiftView() {
    if (m_attached) GiftHost::detach(this);
}

QQuickFramebufferObject::Renderer *GiftView::createRenderer() const {
    // Render thread, GUI thread blocked.
    return new GiftRenderer(m_shared);
}

void GiftView::componentComplete() {
    QQuickFramebufferObject::componentComplete();
    m_attached = GiftHost::attach(this);
    m_shared->attached.store(m_attached);
    if (!m_attached) {
        qCWarning(lcGift) << "another GiftView is attached to the program already; this one stays black";
        return;
    }
    m_appActive = QGuiApplication::applicationState() == Qt::ApplicationActive ||
                  qgetenv("GIFT_HOST_ASSUME_ACTIVE") == "1";
    updateLayout();
    reportSafeArea();
    updateContinuous();
    if (GiftHost::takeFrameRequest()) scheduleFrame();
}

void GiftView::geometryChanged(const QRectF &newGeometry, const QRectF &oldGeometry) {
    QQuickFramebufferObject::geometryChanged(newGeometry, oldGeometry);
    if (newGeometry.size() != oldGeometry.size()) {
        // A rotation: the keyboard hid for it, not because of the user.
        if (m_kbHiddenTimer.isActive()) m_kbHiddenTimer.start();
        updateLayout();
        reportSafeArea();
        updateKeyboard();
        scheduleFrame();
    }
}

void GiftView::itemChange(ItemChange change, const ItemChangeData &value) {
    QQuickFramebufferObject::itemChange(change, value);
    if (change == ItemSceneChange && value.window) {
        updateLayout(); // the device pixel ratio is the window's
    } else if (change == ItemVisibleHasChanged) {
        // A hidden view (another page in front) renders nothing: Qt would
        // keep rendering an invisible framebuffer item in continuous mode.
        qCDebug(lcGift) << "view" << (value.boolValue ? "shown" : "hidden");
        updateContinuous();
        scheduleFrame();
    }
}

void GiftView::setOrientationChanging(bool changing) {
    if (changing == m_orientationChanging) return;
    m_orientationChanging = changing;
    qCDebug(lcGift) << "orientation transition" << (changing ? "started" : "finished");
    // A keyboard hidden for the transition gets its grace from the end.
    if (!changing && m_kbHiddenTimer.isActive()) m_kbHiddenTimer.start();
    emit orientationChangingChanged();
}

void GiftView::setSilicaPixelRatio(qreal r) {
    if (r <= 0 || qFuzzyCompare(r, m_silicaPixelRatio)) return;
    m_silicaPixelRatio = r;
    updateLayout();
    reportSafeArea();
}

void GiftView::setDensityFactor(qreal f) {
    if (f <= 0 || qFuzzyCompare(f, m_densityFactor)) return;
    m_densityFactor = f;
    updateLayout();
    reportSafeArea();
}

void GiftView::setSafeArea(qreal &field, qreal v) {
    if (qFuzzyCompare(field + 1, v + 1)) return;
    field = v;
    emit safeAreaChanged();
    reportSafeArea();
}

qreal GiftView::giftScale() const {
    if (envScale() > 0) return envScale();
    const qreal dpr = window() ? window()->effectiveDevicePixelRatio() : 1;
    return dpr * m_silicaPixelRatio * m_densityFactor;
}

QPointF GiftView::toLogical(const QPointF &itemPos) const {
    const qreal dpr = window() ? window()->effectiveDevicePixelRatio() : 1;
    return itemPos * (dpr / giftScale());
}

void GiftView::updateLayout() {
    const gift_host_callbacks *cb = GiftHost::callbacks();
    if (!m_attached || !cb || width() <= 0 || height() <= 0) return;
    const qreal s = giftScale();
    const QPointF size = toLogical(QPointF(width(), height()));
    if (m_layoutReported && qFuzzyCompare(size.x(), m_logicalWidth) && qFuzzyCompare(size.y(), m_logicalHeight) &&
        qFuzzyCompare(s, m_reportedScale))
        return;
    m_layoutReported = true;
    m_logicalWidth = size.x();
    m_logicalHeight = size.y();
    m_reportedScale = s;
    qCInfo(lcGift) << "layout:" << m_logicalWidth << "x" << m_logicalHeight << "logical px at scale" << s
                   << "(item" << width() << "x" << height() << ", Theme.pixelRatio" << m_silicaPixelRatio
                   << ", devicePixelRatio" << (window() ? window()->effectiveDevicePixelRatio() : 1) << ")";
    cb->layout(m_logicalWidth, m_logicalHeight, s);
    emit layoutChanged();
}

void GiftView::reportSafeArea() {
    const gift_host_callbacks *cb = GiftHost::callbacks();
    if (!m_attached || !cb) return;
    const QPointF tl = toLogical(QPointF(m_safeLeft, m_safeTop));
    const QPointF br = toLogical(QPointF(m_safeRight, m_safeBottom));
    cb->safe_area(tl.x(), tl.y(), br.x(), br.y());
}

bool GiftView::explicitRendering() const { return GiftHost::explicitRendering(); }

void GiftView::updateContinuous() {
    const bool c = m_attached && m_appActive && isVisible() && !GiftHost::explicitRendering();
    m_shared->continuous.store(c);
    if (c) scheduleFrame();
    emit statsChanged();
}

void GiftView::scheduleFrame() {
    if (m_attached && isVisible()) update();
}

void GiftView::onFrameRequested() {
    if (GiftHost::takeFrameRequest()) scheduleFrame();
}

void GiftView::onRenderingModeChanged() { updateContinuous(); }

void GiftView::onApplicationActiveChanged(bool active) {
    m_appActive = active || qgetenv("GIFT_HOST_ASSUME_ACTIVE") == "1";
    if (!m_appActive) {
        cancelTouches();
        releaseKeys();
        // The context must survive the window being hidden (gift_host.h).
        if (window())
            qCInfo(lcGift) << "inactive; the window keeps its GL context" << window()->isPersistentOpenGLContext()
                           << "and scene graph" << window()->isPersistentSceneGraph();
    }
    updateContinuous();
}

/* ---- touch and mouse ---------------------------------------------------------- */

void GiftView::touchEvent(QTouchEvent *event) {
    const gift_host_callbacks *cb = GiftHost::callbacks();
    if (!m_attached || !cb) {
        event->ignore();
        return;
    }
    if (event->type() == QEvent::TouchCancel) {
        qCDebug(lcGift) << "touch cancelled";
        cancelTouches();
        event->accept();
        return;
    }
    for (const QTouchEvent::TouchPoint &p : event->touchPoints()) {
        int32_t phase;
        switch (p.state()) {
        case Qt::TouchPointPressed: phase = GIFT_TOUCH_BEGAN; break;
        case Qt::TouchPointMoved: phase = GIFT_TOUCH_MOVED; break;
        case Qt::TouchPointReleased: phase = GIFT_TOUCH_ENDED; break;
        default: continue; // stationary
        }
        const QPointF lp = toLogical(p.pos());
        if (phase == GIFT_TOUCH_BEGAN) {
            m_touches.insert(p.id(), lp);
        } else if (!m_touches.contains(p.id())) {
            // Cancelled since it was pressed (the application went inactive,
            // Qt keeps delivering the point): gift has forgotten it, and
            // a move or release now would be a press and tap it never made.
            continue;
        } else if (phase == GIFT_TOUCH_ENDED) {
            m_touches.remove(p.id());
        } else {
            m_touches.insert(p.id(), lp);
        }
        if (phase != GIFT_TOUCH_MOVED) qCDebug(lcGift) << "touch" << p.id() << phase << lp;
        cb->touch(p.id(), phase, lp.x(), lp.y());
    }
    // Key events (a hardware keyboard, the input method's keys) go to the
    // item with active focus; take it when touched.
    if (event->type() == QEvent::TouchBegin && !hasActiveFocus()) forceActiveFocus(Qt::MouseFocusReason);
    event->accept();
    scheduleFrame();
}

void GiftView::touchUngrabEvent() {
    // Someone else took the touch: Silica's page stack starting a swipe, a
    // flickable parent, the system. gift hears a cancel.
    qCDebug(lcGift) << "touch ungrabbed";
    cancelTouches();
}

void GiftView::cancelTouches() {
    const gift_host_callbacks *cb = GiftHost::callbacks();
    if (!cb) return;
    for (auto it = m_touches.constBegin(); it != m_touches.constEnd(); ++it)
        cb->touch(it.key(), GIFT_TOUCH_CANCELLED, it.value().x(), it.value().y());
    m_touches.clear();
    if (m_mouseDown) {
        cb->touch(kMouseTouchId, GIFT_TOUCH_CANCELLED, m_mousePos.x(), m_mousePos.y());
        m_mouseDown = false;
    }
    scheduleFrame();
}

// Mouse input is a fallback for desktop sessions and the SDK emulator. Touch
// is accepted above, so Qt does not synthesise mouse events from it.
void GiftView::mousePressEvent(QMouseEvent *event) {
    const gift_host_callbacks *cb = GiftHost::callbacks();
    if (!m_attached || !cb || event->source() != Qt::MouseEventNotSynthesized) {
        event->ignore();
        return;
    }
    m_mouseDown = true;
    m_mousePos = toLogical(event->localPos());
    cb->touch(kMouseTouchId, GIFT_TOUCH_BEGAN, m_mousePos.x(), m_mousePos.y());
    if (!hasActiveFocus()) forceActiveFocus(Qt::MouseFocusReason);
    event->accept();
    scheduleFrame();
}

void GiftView::mouseMoveEvent(QMouseEvent *event) {
    const gift_host_callbacks *cb = GiftHost::callbacks();
    if (!m_mouseDown || !cb) return;
    m_mousePos = toLogical(event->localPos());
    cb->touch(kMouseTouchId, GIFT_TOUCH_MOVED, m_mousePos.x(), m_mousePos.y());
    event->accept();
    scheduleFrame();
}

void GiftView::mouseReleaseEvent(QMouseEvent *event) {
    const gift_host_callbacks *cb = GiftHost::callbacks();
    if (!m_mouseDown || !cb) return;
    m_mouseDown = false;
    m_mousePos = toLogical(event->localPos());
    cb->touch(kMouseTouchId, GIFT_TOUCH_ENDED, m_mousePos.x(), m_mousePos.y());
    event->accept();
    scheduleFrame();
}

void GiftView::mouseUngrabEvent() {
    const gift_host_callbacks *cb = GiftHost::callbacks();
    if (!m_mouseDown || !cb) return;
    m_mouseDown = false;
    cb->touch(kMouseTouchId, GIFT_TOUCH_CANCELLED, m_mousePos.x(), m_mousePos.y());
    scheduleFrame();
}

/* ---- input method ------------------------------------------------------------------ */

void GiftView::startTextInput(const QString &text, int selStart, int selEnd, const QRect &caret, int generation) {
    if (!m_attached) return;
    QInputMethod *im = QGuiApplication::inputMethod();
    const qreal dpr = window() ? window()->effectiveDevicePixelRatio() : 1;
    m_caretRect = QRectF(caret.x() / dpr, caret.y() / dpr, caret.width() / dpr, caret.height() / dpr);
    m_imeGeneration = generation;

    // The program reseeds after every state it receives (the caret moved,
    // the generation advanced). A reseed with what the input method itself
    // produced must not disturb it: resetting Maliit would drop its preedit
    // and its word prediction context. See classifyReseed.
    const bool wasActive = m_imeActive;
    const Reseed kind = wasActive ? classifyReseed(m_ime, m_lastReported, text, selStart, selEnd) : Reseed::Replace;
    if (kind == Reseed::Unchanged || kind == Reseed::KeepPreedit) {
        qCDebug(lcGift) << "text input reseeded" << (kind == Reseed::Unchanged ? "unchanged" : "keeping the preedit")
                        << "generation" << generation;
        im->update(Qt::ImCursorRectangle);
        if (!im->isVisible()) im->show();
        // The program knows the preedit only as the composition of the
        // previous seed: report the buffer for this one, so that the
        // program's baseline is the seed and the preedit composes on it.
        if (kind == Reseed::KeepPreedit) forceReportImeState();
        return;
    }

    qCDebug(lcGift) << "text input started: selection" << selStart << selEnd << "caret" << m_caretRect
                    << "generation" << generation << (wasActive ? "(content changed)" : "");
    m_ime.seed(text, selStart, selEnd);
    m_lastReported = m_ime.state();
    m_imeActive = true;
    m_kbHiddenTimer.stop();
    setFlag(ItemAcceptsInputMethod, true);
    if (!hasActiveFocus()) forceActiveFocus(Qt::OtherFocusReason);
    if (wasActive) im->reset(); // the content changed under the input method
    im->update(Qt::ImQueryAll);
    im->show();
    emit textInputChanged();
}

void GiftView::dismissTextInput() {
    if (!m_imeActive) return;
    qCDebug(lcGift) << "text input dismissed by the program";
    QInputMethod *im = QGuiApplication::inputMethod();
    // Events the reset provokes (a commit of the preedit) are dropped.
    m_imeDismissing = true;
    im->reset();
    m_imeActive = false;
    setFlag(ItemAcceptsInputMethod, false);
    im->hide();
    im->update(Qt::ImQueryAll);
    m_ime.clear();
    m_lastReported = ImeState();
    m_kbHiddenTimer.stop();
    m_imeDismissing = false;
    emit textInputChanged();
}

void GiftView::endTextInputByUser() {
    if (!m_imeActive) return;
    qCDebug(lcGift) << "text input ended by the user";
    m_imeActive = false;
    setFlag(ItemAcceptsInputMethod, false);
    QGuiApplication::inputMethod()->update(Qt::ImQueryAll);
    m_ime.clear();
    m_lastReported = ImeState();
    releaseKeys();
    if (const gift_host_callbacks *cb = GiftHost::callbacks()) cb->text_input_ended();
    emit textInputChanged();
    scheduleFrame();
}

void GiftView::reportImeState() {
    const gift_host_callbacks *cb = GiftHost::callbacks();
    if (!cb) return;
    const ImeState st = m_ime.state();
    if (st == m_lastReported) return;
    m_lastReported = st;
    const QByteArray utf8 = st.text.toUtf8();
    qCDebug(lcGift) << "text input state: selection" << st.selectionStart << st.selectionEnd << "composing"
                    << st.composingStart << st.composingEnd << "generation" << m_imeGeneration;
    cb->text_input_state(utf8.constData(), utf8.size(), st.selectionStart, st.selectionEnd, st.composingStart,
                         st.composingEnd, m_imeGeneration);
    scheduleFrame();
}

void GiftView::forceReportImeState() {
    m_lastReported = ImeState();
    m_lastReported.selectionStart = -1; // differs from every real state
    reportImeState();
}

bool GiftView::sendKey(QKeyEvent *event, bool pressed) {
    const gift_host_callbacks *cb = GiftHost::callbacks();
    const int key = giftKeyOf(event->key());
    if (!cb || !key) return false;
    // gift repeats a held key itself; Qt's repeats would be presses.
    if (event->isAutoRepeat()) return true;
    if (pressed) {
        m_keysDown.insert(key);
    } else if (!m_keysDown.remove(key)) {
        return false; // its press went elsewhere (into the buffer)
    }
    qCDebug(lcGift) << "key" << key << (pressed ? "down" : "up");
    cb->key(key, pressed ? 1 : 0);
    scheduleFrame();
    return true;
}

void GiftView::releaseKeys() {
    const gift_host_callbacks *cb = GiftHost::callbacks();
    if (cb)
        for (int key : m_keysDown) cb->key(key, 0);
    m_keysDown.clear();
}

QVariant GiftView::inputMethodQuery(Qt::InputMethodQuery query) const {
    switch (query) {
    case Qt::ImEnabled: return m_imeActive;
    case Qt::ImHints: return int(Qt::ImhNone); // ABI v1 carries no hints
    case Qt::ImCursorRectangle: return m_imeActive ? m_caretRect : QRectF();
    case Qt::ImCursorPosition: return m_ime.cursor();
    case Qt::ImAnchorPosition: return m_ime.anchor();
    case Qt::ImSurroundingText: return m_ime.text();
    case Qt::ImCurrentSelection: return m_ime.selectedText();
    case Qt::ImAbsolutePosition: return m_ime.cursor();
    case Qt::ImTextBeforeCursor: return m_ime.text().left(m_ime.cursor());
    case Qt::ImTextAfterCursor: return m_ime.text().mid(m_ime.cursor());
    case Qt::ImMaximumTextLength: return QVariant(); // unlimited
    case Qt::ImEnterKeyType: return int(Qt::EnterKeyDefault);
    default: return QQuickFramebufferObject::inputMethodQuery(query);
    }
}

void GiftView::inputMethodEvent(QInputMethodEvent *event) {
    if (!m_imeActive || m_imeDismissing) {
        event->ignore();
        return;
    }
    ImeBuffer::Selection selection;
    int preeditCursor = -1;
    for (const QInputMethodEvent::Attribute &a : event->attributes()) {
        if (a.type == QInputMethodEvent::Cursor) {
            preeditCursor = a.start;
        } else if (a.type == QInputMethodEvent::Selection) {
            selection.present = true;
            selection.start = a.start;
            selection.length = a.length;
        }
    }
    qCDebug(lcGift) << "input method event: commit" << event->commitString().size() << "units, preedit"
                    << event->preeditString().size() << "units, replacement" << event->replacementStart()
                    << event->replacementLength() << (selection.present ? "with selection" : "");
    m_ime.apply(event->commitString(), event->replacementStart(), event->replacementLength(), event->preeditString(),
                preeditCursor, selection);
    event->accept();
    reportImeState();
    QGuiApplication::inputMethod()->update(Qt::ImQueryInput);
}

void GiftView::keyPressEvent(QKeyEvent *event) {
    const gift_host_callbacks *cb = GiftHost::callbacks();
    if (!m_attached || !cb) {
        event->ignore();
        return;
    }
    const QString text = event->text();
    const bool printable = !text.isEmpty() && text.at(0).isPrint();

    if (m_imeActive) {
        bool changed = false;
        switch (event->key()) {
        case Qt::Key_Backspace: changed = m_ime.backspace(); break;
        case Qt::Key_Delete: changed = m_ime.deleteForward(); break;
        case Qt::Key_Left: changed = m_ime.moveCursor(-1); break;
        case Qt::Key_Right: changed = m_ime.moveCursor(+1); break;
        case Qt::Key_Home: changed = m_ime.moveCursorTo(0); break;
        case Qt::Key_End: changed = m_ime.moveCursorTo(m_ime.text().size()); break;
        case Qt::Key_Return:
        case Qt::Key_Enter:
            // A key, not a line break (gift_host.h, key): a single-line field
            // submits, a multi-line one inserts the line break itself, which
            // comes back as a reseed. The buffer stays as the field is.
            sendKey(event, true);
            event->accept();
            return;
        default:
            if (printable) {
                m_ime.insert(text); // a hardware keyboard while the session is on
                changed = true;
                break;
            }
            if (sendKey(event, true)) { // Tab, Escape, Up, Down, ...
                event->accept();
                return;
            }
            event->ignore();
            return;
        }
        event->accept();
        if (changed) {
            reportImeState();
            QGuiApplication::inputMethod()->update(Qt::ImQueryInput);
        }
        return;
    }

    // Outside a session: a hardware keyboard. A space is a key and text.
    // Characters repeat as the platform repeats them (as GLFW's character
    // callback does on the desktop); keys do not (sendKey).
    bool handled = sendKey(event, true);
    if (printable) {
        const QByteArray utf8 = text.toUtf8();
        cb->text(utf8.constData());
        handled = true;
    }
    if (!handled) {
        event->ignore();
        return;
    }
    event->accept();
    scheduleFrame();
}

void GiftView::keyReleaseEvent(QKeyEvent *event) {
    if (!m_attached || !sendKey(event, false)) {
        event->ignore();
        return;
    }
    event->accept();
}

// updateKeyboard reports the part of the view the keyboard leaves visible.
// QInputMethod::keyboardRectangle is in the window's (the screen's portrait)
// coordinates, while Silica rotates the page inside the window, so the
// rectangle is mapped through the item's transform. Silica's ApplicationWindow
// also shrinks the page stack by the keyboard's height (_resizeContent), so on
// a device the keyboard rarely overlaps the view at all: the view gets a new
// layout instead.
void GiftView::updateKeyboard() {
    const gift_host_callbacks *cb = GiftHost::callbacks();
    if (!m_attached || !cb || width() <= 0 || height() <= 0) return;
    QInputMethod *im = QGuiApplication::inputMethod();
    const bool visible = im->isVisible();
    const QRectF item(0, 0, width(), height());
    QRectF region = item;
    if (visible && window()) {
        const QRectF kb = mapRectFromScene(im->keyboardRectangle()).intersected(item);
        if (!kb.isEmpty()) {
            // The largest band of the view beside the keyboard.
            const QRectF above(0, 0, width(), kb.top());
            const QRectF below(0, kb.bottom(), width(), height() - kb.bottom());
            const QRectF left(0, 0, kb.left(), height());
            const QRectF right(kb.right(), 0, width() - kb.right(), height());
            region = above;
            for (const QRectF &r : {below, left, right})
                if (r.width() * r.height() > region.width() * region.height()) region = r;
        }
    }
    const qreal dpr = window() ? window()->effectiveDevicePixelRatio() : 1;
    const QRect phys(qRound(region.x() * dpr), qRound(region.y() * dpr), qRound(region.width() * dpr),
                     qRound(region.height() * dpr));
    if (m_kbReported && visible == m_kbVisible && phys == m_kbRegion) return;
    m_kbReported = true;
    m_kbVisible = visible;
    m_kbRegion = phys;
    qCDebug(lcGift) << "keyboard" << (visible ? "shown" : "hidden") << "visible region" << phys;
    cb->keyboard_changed(visible ? 1 : 0, phys.x(), phys.y(), phys.width(), phys.height());
    emit textInputChanged();
    scheduleFrame();
}

/* ---- statistics ------------------------------------------------------------------- */

QString GiftView::glInfo() const {
    QMutexLocker lock(&m_shared->mutex);
    return m_shared->glInfo;
}

void GiftView::updateStats() {
    const int frames = m_shared->frames.load();
    const qint64 nanos = m_shared->renderNanos.exchange(0);
    const qint64 ms = m_statsClock.restart();
    const int n = frames - m_statsFrames;
    // While another page covers the view nothing renders (updateContinuous);
    // keep the last figures for the info page rather than show zeros.
    if (n == 0 && !isVisible()) return;
    m_statsFrames = frames;
    m_fps = ms > 0 ? n * 1000.0 / ms : 0;
    m_avgRenderMs = n > 0 ? nanos / 1e6 / n : 0;
    emit statsChanged();
}
