import QtQuick
import Quickshell.Io

QtObject {
    id: root
    property string path: ""
    property int revision: 0
    property var strings: ({})
    function contains(key) { return Object.prototype.hasOwnProperty.call(strings, key); }
    function value(key) { return contains(key) ? String(strings[key]) : ""; }
    function load() {
        let next = ({});
        try { const text = file.text(); if (text) next = JSON.parse(text); } catch (e) {}
        strings = next && typeof next === "object" ? next : ({});
        revision++;
    }
    property FileView file: FileView {
        path: root.path
        blockLoading: true
        watchChanges: true
        printErrors: false
        onLoaded: root.load()
        onLoadFailed: { root.strings = ({}); root.revision++; }
        onFileChanged: reload()
    }
}
