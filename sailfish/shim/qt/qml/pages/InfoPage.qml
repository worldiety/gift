// InfoPage.qml - what the host knows about the gift view, for testers.
import QtQuick 2.0
import Sailfish.Silica 1.0

Page {
    id: page

    property Item gift

    allowedOrientations: Orientation.All

    function appState(s) {
        switch (s) {
        case Qt.ApplicationActive: return "active"
        case Qt.ApplicationInactive: return "inactive"
        case Qt.ApplicationSuspended: return "suspended"
        default: return "hidden"
        }
    }

    SilicaFlickable {
        anchors.fill: parent
        contentHeight: column.height + Theme.paddingLarge

        Column {
            id: column
            width: parent.width

            PageHeader { title: "Gift host" }

            DetailItem { label: "Build"; value: typeof giftBuild !== "undefined" ? giftBuild : "-" }

            SectionHeader { text: "Layout" }
            DetailItem {
                label: "View (logical px)"
                value: gift ? Math.round(gift.logicalWidth) + " × " + Math.round(gift.logicalHeight) : "-"
            }
            DetailItem { label: "Scale"; value: gift ? gift.giftScale.toFixed(3) : "-" }
            DetailItem { label: "Theme.pixelRatio"; value: Theme.pixelRatio }
            DetailItem { label: "Screen (px)"; value: Screen.width + " × " + Screen.height }
            DetailItem { label: "Orientation"; value: page.isPortrait ? "portrait" : "landscape" }
            DetailItem {
                label: "Safe area (px)"
                value: gift ? [gift.safeAreaLeft, gift.safeAreaTop, gift.safeAreaRight, gift.safeAreaBottom].join(", ") : "-"
            }

            SectionHeader { text: "Rendering" }
            DetailItem { label: "Mode"; value: gift ? (gift.explicitRendering ? "on demand" : "continuous") : "-" }
            DetailItem { label: "Frames"; value: gift ? gift.framesRendered : "-" }
            DetailItem { label: "Frames per second"; value: gift ? gift.framesPerSecond.toFixed(1) : "-" }
            DetailItem { label: "Render call"; value: gift ? gift.averageRenderMs.toFixed(2) + " ms" : "-" }
            DetailItem { label: "OpenGL"; value: gift ? gift.glInfo : "-" }
            TextSwitch {
                text: "Mirror vertically"
                description: "On by default. Turn off only if the gift view is upside down, and report it."
                checked: gift ? gift.mirrorVertically : false
                onClicked: if (gift) gift.mirrorVertically = checked
            }

            SectionHeader { text: "Input" }
            DetailItem { label: "Application"; value: appState(Qt.application.state) }
            DetailItem { label: "Text input"; value: gift && gift.textInputActive ? "active" : "inactive" }
            DetailItem {
                label: "Keyboard leaves (px)"
                value: gift ? gift.keyboardVisibleRegion.x + ", " + gift.keyboardVisibleRegion.y + "  "
                              + gift.keyboardVisibleRegion.width + " × " + gift.keyboardVisibleRegion.height : "-"
            }
        }

        VerticalScrollDecorator { }
    }
}
