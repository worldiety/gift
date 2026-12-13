// GiftPage.qml - a Silica page filled by the gift view.
import QtQuick 2.0
import Sailfish.Silica 1.0
import Gift 1.0

Page {
    id: page

    allowedOrientations: Orientation.All

    // gift paints the whole page, under the display cutout too, and is told
    // about the cutout as a safe area on whichever side it is.
    readonly property real cutout: Screen.hasCutouts ? Screen.topCutout.height : 0

    GiftView {
        id: gift
        anchors.fill: parent
        // See giftview.h: scale = Theme.pixelRatio * 1.5 (densityFactor).
        silicaPixelRatio: Theme.pixelRatio
        safeAreaTop: page.orientation === Orientation.Portrait ? page.cutout : 0
        safeAreaBottom: page.orientation === Orientation.PortraitInverted ? page.cutout : 0
        safeAreaLeft: page.orientation === Orientation.Landscape ? page.cutout : 0
        safeAreaRight: page.orientation === Orientation.LandscapeInverted ? page.cutout : 0
        // The keyboard hides during the rotation; that does not end typing.
        orientationChanging: page.orientationTransitionRunning
    }

    // A native page beside the gift view, reached by swiping left: what the
    // host measured, and Silica's page-stack swipe to compare with gift's
    // own gestures.
    onStatusChanged: {
        if (status === PageStatus.Active && !pageStack.nextPage(page)) {
            pageStack.pushAttached(Qt.resolvedUrl("InfoPage.qml"), { gift: gift })
        }
    }
}
