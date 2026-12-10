pragma Singleton
import QtQuick
import Quickshell
import Quickshell.Io

Singleton {
    id: root
    readonly property bool connected: socket.connected && root.hello
    readonly property string socketPath: Quickshell.env("RYONI_BUS_SOCKET") || ""
    readonly property string clientName: "shell"
    property bool hello: false
    property int serial: 0
    property var subscriptions: ({})
    property var callbacks: ({})
    property var states: ({})
    property var revisions: ({})
    property var targets: ({})
    property var handlers: []

    function send(message) {
        if (!socket.connected) return false;
        socket.write(JSON.stringify(message) + "\n");
        socket.flush();
        return true;
    }
    function subscribe(topic, fn) {
        const id = ++serial;
        subscriptions[id] = { topic: topic, fn: fn };
        if (connected) send({ op: "sub", topics: [topic] });
        if (topic in states) fn(states[topic], { paths: null });
        return id;
    }
    function unsubscribe(id) {
        const old = subscriptions[id];
        delete subscriptions[id];
        if (!old) return;
        for (const key in subscriptions)
            if (subscriptions[key].topic === old.topic) return;
        send({ op: "unsub", topics: [old.topic] });
    }
    function seed(topic, data) {
        if (connected || topic in revisions) return;
        deliver(topic, data, { paths: null });
    }
    function deliver(topic, data, info) {
        states[topic] = data;
        for (const id in subscriptions) {
            const item = subscriptions[id];
            if (item.topic === topic) item.fn(data, info);
        }
    }
    function request(message, cb) {
        const id = ++serial;
        message.id = id;
        if (!connected) { if (cb) cb(false, null, "Oni's desktop service is disconnected."); return id; }
        if (cb) callbacks[id] = { fn: cb, deadline: Date.now() + 30000 };
        send(message);
        return id;
    }
    function call(method, args, cb) { return request({ op: "call", method: method, args: args || {} }, cb); }
    function run(line, cb, stdin) { return request({ op: "run", line: line, stdin: stdin || "" }, cb); }
    function ipc(target, fn, args, cb, client) { return request({ op: "ipc", target: target, fn: fn, args: args || [], client: client || "shell" }, cb); }
    function ipcGet(target, prop, cb, client) { return request({ op: "ipc", target: target, prop: prop, client: client || "shell" }, cb); }
    function cancel(id) { delete callbacks[id]; }
    function serve(target, handler) { targets[target] = handler; if (connected) send({ op: "serve", targets: [target] }); }
    function unserve(target, handler) {
        if (targets[target] !== handler) return;
        delete targets[target]; send({ op: "unserve", targets: [target] });
    }
    function serveAs(handler, target) {
        for (const name in targets) if (targets[name] === handler && name !== target) unserve(name, handler);
        if (target) serve(target, handler);
    }
    function receive(line) {
        let message;
        try { message = JSON.parse(line); } catch (e) { return; }
        if (message.op === "hello") {
            hello = true;
            const topics = [];
            for (const id in subscriptions) if (topics.indexOf(subscriptions[id].topic) < 0) topics.push(subscriptions[id].topic);
            if (topics.length) send({ op: "sub", topics: topics });
            const names = Object.keys(targets);
            if (names.length) send({ op: "serve", targets: names });
        } else if (message.op === "reply") {
            const callback = callbacks[message.id]; delete callbacks[message.id];
            if (callback) callback.fn(message.ok === true, message.result, message.error || "");
        } else if (message.op === "state" || message.op === "event") {
            let data = message.data;
            let paths = null;
            if (message.patch) {
                if (revisions[message.topic] !== message.base || !(message.topic in states)) {
                    send({ op: "unsub", topics: [message.topic] });
                    send({ op: "sub", topics: [message.topic] });
                    return;
                }
                data = JSON.parse(JSON.stringify(states[message.topic]));
                paths = [];
                for (const op of message.patch) {
                    let object = data;
                    const path = op.p;
                    if (!path || !path.length) continue;
                    let safe = true;
                    for (const key of path) if (key === "__proto__" || key === "constructor" || key === "prototype") safe = false;
                    if (!safe) continue;
                    for (let i = 0; i < path.length - 1; i++) object = object[path[i]];
                    if (op.x) delete object[path[path.length - 1]];
                    else object[path[path.length - 1]] = op.v;
                    paths.push(path.join("."));
                }
            }
            if (message.op === "state") revisions[message.topic] = message.rev;
            deliver(message.topic, data, { paths: paths, dropped: message.dropped || 0 });
        } else if (message.op === "cmd") {
            const handler = targets[message.target];
            let result;
            try {
                if (!handler) throw new Error("target not found");
                if (message.prop) {
                    if (!(message.prop in handler)) throw new Error("property not found");
                    result = handler[message.prop];
                } else {
                    if (typeof handler[message.fn] !== "function") throw new Error("function not found");
                    result = handler[message.fn].apply(handler, message.args || []);
                }
                send({ op: "done", id: message.id, ok: true, result: result === undefined ? null : result });
            } catch (e) { send({ op: "done", id: message.id, ok: false, error: String(e.message || e) }); }
        }
    }
    Socket {
        id: socket
        path: root.socketPath
        connected: root.socketPath !== ""
        parser: SplitParser { onRead: data => root.receive(data) }
        onConnectedChanged: {
            root.hello = false;
            if (connected) {
                root.sendHandshake();
            } else {
                const pending = root.callbacks;
                root.callbacks = ({});
                root.revisions = ({});
                for (const id in pending) pending[id].fn(false, null, "Oni's desktop service disconnected.");
            }
        }
    }
    function sendHandshake() {
        socket.write("bus " + JSON.stringify({ v: 1, client: clientName, pid: 0 }) + "\n");
        socket.flush();
    }
    Timer {
        interval: 1000
        repeat: true
        running: true
        onTriggered: {
            if (!socket.connected && root.socketPath !== "") socket.connected = true;
            const now = Date.now();
            for (const id in root.callbacks) {
                const callback = root.callbacks[id];
                if (now < callback.deadline) continue;
                delete root.callbacks[id];
                callback.fn(false, null, "Oni's desktop service did not answer in time.");
            }
        }
    }
}
