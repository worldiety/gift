// gift-host.qml - the window of a gift program on Sailfish OS: a Silica
// ApplicationWindow whose first page is the gift view. The host loads this
// file from its resources unless the application installs its own copy as
// /usr/share/<app>/qml/<app>.qml.
import QtQuick 2.0
import Sailfish.Silica 1.0
import "pages"

ApplicationWindow {
    initialPage: Component { GiftPage { } }
    cover: Qt.resolvedUrl("cover/CoverPage.qml")
    allowedOrientations: Orientation.All

    // Keep the GL context and the scene graph while the window is hidden:
    // the gift program's textures live in that context (see gift_host.h).
    // The host sets the same on the window after loading this file.
    _persistentOpenGLContext: true
    _persistentSceneGraph: true
}
