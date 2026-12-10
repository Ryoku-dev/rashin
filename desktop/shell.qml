pragma ComponentBehavior: Bound
import QtQuick
import Quickshell
import Quickshell.Wayland
import Lithic
import Ryoku.Ui
import Ryoku.Ui.Singletons
import "oni" as Oni
import "ask/views" as Ask

ShellRoot {
    id: root
    property bool asking: false
    property var askScreen: null
    function openAsk(text) {
        helperSurface.drop();
        helperSurface.call("dismiss", {});
        screenAssistant.close();
        root.askScreen = root.screenFor(Wm.focusedOutput);
        input.text = text || "";
        root.asking = true;
        Qt.callLater(() => input.forceActiveFocus());
    }
    function screenFor(name) {
        for (const screen of Quickshell.screens) if (screen.name === name) return screen;
        return Quickshell.screens.length ? Quickshell.screens[0] : null;
    }
    Oni.OniApproval {}
    Oni.OniHelper { id: helperSurface }
    Oni.OniScreen { id: screenAssistant }

    BusIpcHandler {
        target: "oni"
        function open(text: string): void { root.openAsk(text); }
        function close(): void { root.asking = false; }
        function helper(): void { helperSurface.open(); }
        function tap(): void { helperSurface.tap(); }
        function summon(): void { helperSurface.summon(); }
        function image(path: string): void { helperSurface.image(path); }
        function region(path: string, output: string, x: string, y: string, w: string, h: string): void {
            helperSurface.region(path, output, Number(x), Number(y), Number(w), Number(h));
        }
        function screen(output: string): void { screenAssistant.open(root.screenFor(output)); }
        function appearance(): string {
            return JSON.stringify({ design: Lithic.design, dark: Lithic.dark, source: Lithic.source,
                colours: Lithic.mode === "follow" ? "wallpaper" : "ryoku",
                ground: String(Lithic.ground), corner: Lithic.cornerRadius(12, 200, 100),
                motion: Lithic.duration(100), uiMotion: Tokens.dur(100) });
        }
    }
    PanelWindow {
        id: window
        visible: root.asking && root.askScreen !== null
        screen: root.askScreen
        color: "transparent"
        exclusionMode: ExclusionMode.Ignore
        WlrLayershell.namespace: "ryoni-ask"
        WlrLayershell.layer: WlrLayer.Overlay
        WlrLayershell.keyboardFocus: visible ? WlrKeyboardFocus.Exclusive : WlrKeyboardFocus.None
        implicitWidth: Math.min(LithicTokens.size.dialogWidth, screen ? screen.width - LithicTokens.size.dialogMargin * 2 : LithicTokens.size.dialogWidth)
        implicitHeight: Math.min(content.implicitHeight + LithicTokens.size.dialogPadding * 2, screen ? screen.height - LithicTokens.size.dialogMargin * 2 : 720)
        CutRect {
            anchors.fill: parent
            fill: Lithic.stone1
            strokeColor: Lithic.vein
            strokeWidth: LithicTokens.size.hairline
            cut: LithicTokens.cut.large
            Column {
                id: content
                anchors { left: parent.left; right: parent.right; top: parent.top; margins: LithicTokens.size.dialogPadding }
                spacing: LithicTokens.size.dialogTitleGap
                Row {
                    width: parent.width
                    Label { width: parent.width - closeButton.width; anchors.verticalCenter: parent.verticalCenter; text: I18n.tr("Ask Oni"); typeRole: "title" }
                    IconPlaque { id: closeButton; glyph: "close"; kind: "quiet"; accessibleName: I18n.tr("Close"); onClicked: root.asking = false }
                }
                Search {
                    id: input
                    glyph: "chat_bubble"
                    accessibleName: I18n.tr("Question for Oni")
                    width: parent.width
                    placeholderText: machine.placeholder
                    readOnly: machine.inputReadOnly
                    onAccepted: machine.activate()
                    Keys.onEscapePressed: event => { if (!machine.handleEscape()) root.asking = false; event.accepted = true; }
                }
                Ask.MachineView {
                    id: machine
                    width: parent.width
                    height: implicitHeight
                    s: Tokens.uiScaleFor(root.askScreen ? root.askScreen.name : "")
                    maximumHeight: Math.max(120, (root.askScreen ? root.askScreen.height : 720) - 240)
                    active: root.asking
                    query: input.text
                    onQueryRequested: text => { input.text = text; input.forceActiveFocus(); }
                    onPopRequested: root.asking = false
                    onAlert: text => notice.text = text
                }
                Label { id: notice; width: parent.width; visible: text !== ""; wrapMode: Text.Wrap; ink: Lithic.jasper }
                Flow {
                    width: parent.width
                    spacing: LithicTokens.size.dialogActionGap
                    Plaque { text: machine.primaryAction ? machine.primaryAction.label : I18n.tr("Ask Oni"); enabled: machine.primaryAction !== null; onClicked: machine.activate() }
                    Plaque { text: I18n.tr("Cancel"); kind: "quiet"; visible: machine.busy; onClicked: machine.activateSecondary() }
                    Plaque { text: I18n.tr("Clear recent questions"); kind: "quiet"; visible: !machine.busy && machine.history.length > 0; onClicked: machine.clearHistory() }
                }
            }
        }
    }
}
