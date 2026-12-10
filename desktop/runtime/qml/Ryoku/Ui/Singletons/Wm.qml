pragma Singleton
import QtQuick
import Quickshell
import Ryoku.Bus

Singleton {
    id: root
    property var state: ({})
    property string focusedOutput: ""
    readonly property bool ready: state.ready === true
    readonly property var outputs: state.outputs || []
    readonly property var windows: state.windows || []
    readonly property var focusedWindow: {
        for (const window of windows)
            if (window.focusOrder === 0 && window.output === focusedOutput) return window;
        return null;
    }
    Component.onCompleted: {
        BusClient.subscribe("wm", function(data) {
            root.state = data || ({});
            root.focusedOutput = String(root.state.focusedOutput || "");
        });
        BusClient.subscribe("wm.focus", function(data) {
            root.focusedOutput = String(data && data.focusedOutput || "");
        });
    }
}
