/*
 * giftview.h - GiftView, the Qt Quick item a gift program draws into.
 *
 * GiftView is a QQuickFramebufferObject: the scene graph gives it an FBO of
 * its size in physical pixels and calls its renderer on the render thread,
 * where the renderer calls the program's render callback with the FBO bound.
 * The texture is then composed by the scene graph like any other item, so
 * Silica's page stack, orientation transitions and cover stay native.
 *
 * Units. Sailfish OS does not use Qt's device pixel ratio: a QML item's
 * coordinates are physical pixels (devicePixelRatio is 1) and Silica scales
 * its own metrics by Theme.pixelRatio. gift's logical pixel is meant to be
 * the size of an iOS point or an Android dp (1/160 inch). Theme.pixelRatio is
 * 1 on the Jolla 1 (about 245 dpi), so one Silica unit is about 245/160 = 1.5
 * of gift's logical pixels:
 *
 *     scale = devicePixelRatio * silicaPixelRatio * densityFactor
 *           = physical pixels per gift logical pixel (densityFactor 1.5)
 *
 * which gives an Xperia 10 III (pixelRatio 1.75) a scale of 2.625 and a view
 * 411 logical pixels wide, as Android gives it 411 dp. The environment
 * variable GIFT_SCALE overrides the result; see README.md.
 *
 * Copyright the gift authors. BSD-2-Clause.
 */
#ifndef GIFT_GIFTVIEW_H
#define GIFT_GIFTVIEW_H

#include <QElapsedTimer>
#include <QHash>
#include <QQuickFramebufferObject>
#include <QRect>
#include <QSet>
#include <QSharedPointer>
#include <QTimer>

#include "imebuffer.h"

class QInputMethodEvent;
class QKeyEvent;
class QMouseEvent;
class QTouchEvent;
struct RenderShared;

class GiftView : public QQuickFramebufferObject {
    Q_OBJECT

    // Inputs, set from QML.
    Q_PROPERTY(qreal silicaPixelRatio READ silicaPixelRatio WRITE setSilicaPixelRatio NOTIFY layoutChanged)
    Q_PROPERTY(qreal densityFactor READ densityFactor WRITE setDensityFactor NOTIFY layoutChanged)
    Q_PROPERTY(qreal safeAreaLeft MEMBER m_safeLeft WRITE setSafeAreaLeft NOTIFY safeAreaChanged)
    Q_PROPERTY(qreal safeAreaTop MEMBER m_safeTop WRITE setSafeAreaTop NOTIFY safeAreaChanged)
    Q_PROPERTY(qreal safeAreaRight MEMBER m_safeRight WRITE setSafeAreaRight NOTIFY safeAreaChanged)
    Q_PROPERTY(qreal safeAreaBottom MEMBER m_safeBottom WRITE setSafeAreaBottom NOTIFY safeAreaChanged)
    // True while the page runs its orientation transition (Silica:
    // Page.orientationTransitionRunning); the keyboard hiding then is not the
    // user putting it away.
    Q_PROPERTY(bool orientationChanging READ orientationChanging WRITE setOrientationChanging NOTIFY
                   orientationChangingChanged)

    // Outputs, for diagnostics in QML (the demo's info page).
    Q_PROPERTY(qreal giftScale READ giftScale NOTIFY layoutChanged)
    Q_PROPERTY(qreal logicalWidth READ logicalWidth NOTIFY layoutChanged)
    Q_PROPERTY(qreal logicalHeight READ logicalHeight NOTIFY layoutChanged)
    Q_PROPERTY(bool attached READ isAttached CONSTANT)
    Q_PROPERTY(int framesRendered READ framesRendered NOTIFY statsChanged)
    Q_PROPERTY(qreal framesPerSecond READ framesPerSecond NOTIFY statsChanged)
    Q_PROPERTY(qreal averageRenderMs READ averageRenderMs NOTIFY statsChanged)
    Q_PROPERTY(QString glInfo READ glInfo NOTIFY statsChanged)
    Q_PROPERTY(bool explicitRendering READ explicitRendering NOTIFY statsChanged)
    Q_PROPERTY(bool textInputActive READ textInputActive NOTIFY textInputChanged)
    Q_PROPERTY(QRect keyboardVisibleRegion READ keyboardVisibleRegion NOTIFY textInputChanged)

public:
    explicit GiftView(QQuickItem *parent = nullptr);
    ~GiftView() override;

    Renderer *createRenderer() const override;

    qreal silicaPixelRatio() const { return m_silicaPixelRatio; }
    void setSilicaPixelRatio(qreal r);
    qreal densityFactor() const { return m_densityFactor; }
    void setDensityFactor(qreal f);
    void setSafeAreaLeft(qreal v) { setSafeArea(m_safeLeft, v); }
    void setSafeAreaTop(qreal v) { setSafeArea(m_safeTop, v); }
    void setSafeAreaRight(qreal v) { setSafeArea(m_safeRight, v); }
    void setSafeAreaBottom(qreal v) { setSafeArea(m_safeBottom, v); }
    bool orientationChanging() const { return m_orientationChanging; }
    void setOrientationChanging(bool changing);

    qreal giftScale() const;
    qreal logicalWidth() const { return m_logicalWidth; }
    qreal logicalHeight() const { return m_logicalHeight; }
    bool isAttached() const { return m_attached; }
    int framesRendered() const { return m_statsFrames; }
    qreal framesPerSecond() const { return m_fps; }
    qreal averageRenderMs() const { return m_avgRenderMs; }
    QString glInfo() const;
    bool explicitRendering() const;
    bool textInputActive() const { return m_imeActive; }
    QRect keyboardVisibleRegion() const { return m_kbRegion; }

    // Called by the host bridge, on the GUI thread.
    void onFrameRequested();
    void onRenderingModeChanged();
    void onApplicationActiveChanged(bool active);
    void startTextInput(const QString &text, int selStart, int selEnd, const QRect &caret, int generation);
    void dismissTextInput();

signals:
    void layoutChanged();
    void safeAreaChanged();
    void statsChanged();
    void textInputChanged();
    void orientationChangingChanged();

protected:
    void componentComplete() override;
    void geometryChanged(const QRectF &newGeometry, const QRectF &oldGeometry) override;
    void itemChange(ItemChange change, const ItemChangeData &value) override;

    void touchEvent(QTouchEvent *event) override;
    void touchUngrabEvent() override;
    void mousePressEvent(QMouseEvent *event) override;
    void mouseMoveEvent(QMouseEvent *event) override;
    void mouseReleaseEvent(QMouseEvent *event) override;
    void mouseUngrabEvent() override;

    QVariant inputMethodQuery(Qt::InputMethodQuery query) const override;
    void inputMethodEvent(QInputMethodEvent *event) override;
    void keyPressEvent(QKeyEvent *event) override;
    void keyReleaseEvent(QKeyEvent *event) override;

private:
    void setSafeArea(qreal &field, qreal v);
    void updateLayout();
    void reportSafeArea();
    void updateContinuous();
    void scheduleFrame();
    QPointF toLogical(const QPointF &itemPos) const;
    void cancelTouches();

    void reportImeState();
    void forceReportImeState();
    bool sendKey(QKeyEvent *event, bool pressed);
    void releaseKeys();
    void startKeyboardHiddenGrace();
    void endTextInputByUser();
    void updateKeyboard();
    void updateStats();

    // The first GiftView of the process is attached to the program; others
    // draw nothing (the ABI has one render target).
    bool m_attached = false;

    qreal m_silicaPixelRatio = 1;
    qreal m_densityFactor = 1.5;
    qreal m_safeLeft = 0, m_safeTop = 0, m_safeRight = 0, m_safeBottom = 0;
    qreal m_logicalWidth = -1, m_logicalHeight = -1, m_reportedScale = -1;
    bool m_layoutReported = false;

    // What the renderer on the render thread shares with the view.
    QSharedPointer<RenderShared> m_shared;
    bool m_appActive = false;

    // Touch points in flight, with their last logical positions, so that an
    // ungrab can cancel them. Only points pressed on the view and not
    // cancelled since are forwarded.
    QHash<int, QPointF> m_touches;
    bool m_mouseDown = false;
    QPointF m_mousePos;

    // The input method session.
    bool m_imeActive = false;
    bool m_imeDismissing = false;
    int m_imeGeneration = 0;
    QRectF m_caretRect; // item coordinates
    ImeBuffer m_ime;
    ImeState m_lastReported;
    QTimer m_kbHiddenTimer;
    bool m_orientationChanging = false;

    // gift_host.h keys the program was told are down.
    QSet<int> m_keysDown;
    QRect m_kbRegion;
    bool m_kbVisible = false;
    bool m_kbReported = false;

    // Statistics, sampled from m_shared once a second.
    QTimer m_statsTimer;
    QElapsedTimer m_statsClock;
    int m_statsFrames = 0;
    qreal m_fps = 0;
    qreal m_avgRenderMs = 0;
};

#endif // GIFT_GIFTVIEW_H
