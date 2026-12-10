#!/usr/bin/env python3
"""Rootless Ryoni lifecycle. Uses only Python's standard library."""
import argparse
import contextlib
import errno
import fcntl
import hashlib
import json
import os
from pathlib import Path
import platform
import shlex
import select
import shutil
import signal
import socket
import stat
import struct
import subprocess
import sys
import tarfile
import tempfile

BINARIES = ('onid', 'ryoni', 'ryoni-app', 'onid-pointer', 'onid-keyboard', 'ryoni-service')
RECEIPT = 'share/ryoni/install-receipt.json'
LOCATION_ENV = ('CLAUDE_CONFIG_DIR', 'CODEX_HOME', 'PI_CODING_AGENT_DIR', 'PI_CONFIG_DIR', 'HERMES_HOME', 'HERMES_PROFILE')
CONTEXT_ENV = LOCATION_ENV + ('XDG_CONFIG_HOME', 'XDG_DATA_HOME', 'XDG_STATE_HOME', 'XDG_CACHE_HOME', 'XDG_RUNTIME_DIR', 'TMPDIR')
LEGACY_BINS = BINARIES + ('ryoni-uninstall', 'ryoni-session-start', 'ryoku-oni', 'ryoku-oni-app')


def xdg(name, fallback):
    value = os.environ.get(name)
    path = Path(value) if value else Path.home() / fallback
    if not path.is_absolute():
        raise RuntimeError(f'{name} must be an absolute path')
    return path


def locations_for(receipt):
    saved = receipt.get('locations', [])
    if isinstance(saved, dict):
        saved = [saved]
    current = {key: os.environ[key] for key in CONTEXT_ENV if os.environ.get(key)}
    unique = {}
    for location in (*saved, current):
        unique[tuple(sorted(location.items()))] = location
    return list(unique.values())


def context_xdg(location, name, fallback):
    return safe(Path(location.get(name) or Path.home() / fallback))


def runtime_dir(location, name):
    if location.get('XDG_RUNTIME_DIR'):
        return safe(Path(location['XDG_RUNTIME_DIR']) / name)
    return safe(Path(location.get('TMPDIR') or '/tmp') / f'{name}-{os.getuid()}')


def ensure_app_closed(locations):
    # NoDumps deliberately hides the app's /proc entry. Its single-instance
    # flock is the authoritative check; do not inspect or reveal its memory.
    locks = set()
    for location in locations:
        runtime = location.get('XDG_RUNTIME_DIR')
        if runtime:
            base = safe(Path(runtime))
            locks.add(base / 'ryoni-app/app.lock')
            locks.add(base / 'ryoni/app.lock')  # Earlier standalone launches.
        else:
            locks.add(runtime_dir(location, 'ryoni') / 'app.lock')
    for path in sorted(locks):
        safe(path)
        try:
            fd = os.open(path, os.O_RDONLY | os.O_CLOEXEC | os.O_NOFOLLOW | os.O_NONBLOCK)
        except FileNotFoundError:
            continue
        try:
            info = os.fstat(fd)
            if not stat.S_ISREG(info.st_mode) or info.st_uid != os.getuid():
                raise RuntimeError(f'app instance lock is not a user-owned regular file: {path}')
            try:
                fcntl.flock(fd, fcntl.LOCK_EX | fcntl.LOCK_NB)
            except OSError as error:
                if error.errno in (errno.EAGAIN, errno.EWOULDBLOCK):
                    raise RuntimeError(f'close the Ryoni app window first so unsaved work is not lost ({path})') from error
                raise
        finally:
            os.close(fd)


def safe(path):
    path = Path(path)
    if not path.is_absolute() or '..' in path.parts or str(path) == '/' or any(c in str(path) for c in '\0\n\r'):
        raise RuntimeError(f'unsafe path: {path}')
    for p in (path, *path.parents):
        if p.is_symlink():
            raise RuntimeError(f'refusing symlink: {p}')
    return path


def digest(path):
    safe(path)
    if not path.exists():
        return None
    if not path.is_file():
        raise RuntimeError(f'not a regular file: {path}')
    h = hashlib.sha256()
    with path.open('rb') as f:
        for block in iter(lambda: f.read(1024 * 1024), b''):
            h.update(block)
    return h.hexdigest()


def atomic(path, data, mode=0o600):
    safe(path)
    path.parent.mkdir(parents=True, exist_ok=True)
    fd, tmp = tempfile.mkstemp(prefix='.ryoni-', dir=path.parent)
    try:
        with os.fdopen(fd, 'wb') as f:
            f.write(data)
            f.flush()
            os.fchmod(f.fileno(), mode)
        os.replace(tmp, path)
    finally:
        if os.path.exists(tmp):
            os.unlink(tmp)


def copy_atomic(path, source, mode, expected):
    safe(path)
    safe(source)
    path.parent.mkdir(parents=True, exist_ok=True)
    fd, tmp = tempfile.mkstemp(prefix='.ryoni-', dir=path.parent)
    try:
        h = hashlib.sha256()
        with os.fdopen(fd, 'wb') as dst, source.open('rb') as src:
            for block in iter(lambda: src.read(1024 * 1024), b''):
                dst.write(block)
                h.update(block)
            dst.flush()
            os.fchmod(dst.fileno(), mode)
        if h.hexdigest() != expected:
            raise RuntimeError(f'source changed during staging: {source}')
        os.replace(tmp, path)
    finally:
        if os.path.exists(tmp):
            os.unlink(tmp)


def json_bytes(value):
    return (json.dumps(value, indent=2, sort_keys=True) + '\n').encode()


def run(argv, check=True, capture=False, location=None):
    env = os.environ.copy()
    if location is not None:
        for key in CONTEXT_ENV:
            env.pop(key, None)
        env.update(location)
    env['PATH'] = str(PREFIX / 'bin') + os.pathsep + env.get('PATH', '/usr/bin:/bin')
    result = subprocess.run([str(a) for a in argv], env=env, check=False,
                            text=True, capture_output=capture, timeout=60)
    if check and result.returncode:
        if capture and result.stderr:
            print(result.stderr, file=sys.stderr, end='')
        raise subprocess.CalledProcessError(result.returncode, result.args)
    return result


def broker_preflight(location=None):
    path = runtime_dir(os.environ if location is None else location, 'onid') / 'start.sock'
    if not path.exists():
        return
    with socket.socket(socket.AF_UNIX, socket.SOCK_STREAM) as s:
        s.settimeout(2)
        try:
            s.connect(str(path))
        except OSError as e:
            if e.errno in (errno.ENOENT, errno.ECONNREFUSED):
                return
            raise RuntimeError(f'cannot inspect existing Oni broker {path}: {e}') from e
        pid, uid, _ = struct.unpack('3i', s.getsockopt(socket.SOL_SOCKET, socket.SO_PEERCRED, 12))
        try:
            exe = Path(os.readlink(f'/proc/{pid}/exe').removesuffix(' (deleted)'))
        except OSError as e:
            raise RuntimeError('cannot identify existing Oni broker; leaving it untouched') from e
        if uid != os.getuid() or exe != PREFIX / 'bin/ryoni-service':
            raise RuntimeError(f'legacy/foreign Oni broker is active ({exe}). Update and restart the Hyperion shell first; Ryoni will not steal its socket or share live Kura state.')


def stop_user_unit(receipt, location):
    paths = receipt.get('files', {})
    units = set()
    for name, sha in paths.items():
        unit = Path(name)
        if unit.parts[-3:] != ('systemd', 'user', 'ryoni.service'):
            continue
        current = digest(unit)
        if current is None:
            continue
        mode = receipt.get('modes', {}).get(name, 0o644)
        if current != sha or stat.S_IMODE(unit.stat().st_mode) != mode:
            raise RuntimeError(f'systemd launch file was modified; stop it explicitly first: {unit}')
        units.add(unit)
    if not units or not shutil.which('systemctl'):
        return
    if run(['systemctl', '--user', 'show-environment'], check=False, capture=True, location=location).returncode:
        return
    properties = 'FragmentPath,ExecStart,MainPID,DropInPaths,LoadState,ExecStartPre,ExecStartPost,ExecStop,ExecStopPost'
    result = run(['systemctl', '--user', 'show', 'ryoni.service', '--property=' + properties], check=False, capture=True, location=location)
    if result.returncode:
        return  # An absent/unloaded unit never prevents direct owned-process cleanup.
    props = dict(line.partition('=')[::2] for line in result.stdout.splitlines() if '=' in line)
    if props.get('LoadState', '') in ('', 'not-found', 'unloaded') and not props.get('FragmentPath') and not props.get('ExecStart'):
        return
    if Path(props.get('FragmentPath', '')) not in units:
        raise RuntimeError('same-name foreign/transient ryoni.service preserved; its FragmentPath is not a receipted unit')
    if props.get('DropInPaths') or any(props.get(key) for key in ('ExecStartPre', 'ExecStartPost', 'ExecStop', 'ExecStopPost')):
        raise RuntimeError('ryoni.service has overridden lifecycle commands/drop-ins; stop it explicitly after review')
    executable = PREFIX / 'bin/ryoni-service'
    command = props.get('ExecStart', '')
    reported = command.split('path=', 1)[-1].split(' ;', 1)[0].strip()
    expected = str(executable)
    if command.count('path=') != 1 or reported not in (expected, expected.replace(' ', '\\x20')):
        raise RuntimeError('same-name ryoni.service runs an unrelated ExecStart; it was not stopped')
    if digest(executable) != paths.get(str(executable)):
        raise RuntimeError('loaded ryoni.service executable has no matching installation receipt')
    pid = int(props.get('MainPID') or 0)
    if pid:
        try:
            proc = Path('/proc') / str(pid)
            actual = Path(os.readlink(proc / 'exe').removesuffix(' (deleted)'))
            running, installed = os.stat(proc / 'exe'), executable.stat()
            if proc.stat().st_uid != os.getuid() or actual != executable or (running.st_dev, running.st_ino) != (installed.st_dev, installed.st_ino):
                raise RuntimeError('same-name ryoni.service MainPID is not the installed Ryoni runtime; it was not stopped')
        except (FileNotFoundError, ProcessLookupError):
            pass
    run(['systemctl', '--user', 'stop', 'ryoni.service'], location=location)


def service_stop(receipt, fallback=None, location=None):
    paths = receipt.get('files', {})
    stop_user_unit(receipt, location)
    runit = context_xdg(os.environ if location is None else location, 'XDG_CONFIG_HOME', '.config') / 'service/ryoni'
    if receipt.get('autostart') == 'runit' and str(runit / 'run') in paths and (runit / 'supervise').exists():
        safe(runit / 'supervise')
        current = digest(runit / 'run')
        if current is not None and (current != paths[str(runit / 'run')] or
                stat.S_IMODE((runit / 'run').stat().st_mode) != receipt.get('modes', {}).get(str(runit / 'run'), 0o755)):
            raise RuntimeError(f'runit launch script was modified; stop it explicitly first: {runit}')
        if not shutil.which('sv'):
            raise RuntimeError('stop the Ryoni user runit service first (sv is missing)')
        run(['sv', 'down', runit], location=location)
    service = PREFIX / 'bin/ryoni-service'
    if service.exists():
        if str(service) not in paths or digest(service) != paths[str(service)]:
            if fallback is None:
                raise RuntimeError(f'cannot safely execute unowned or modified service: {service}')
            service = fallback
        run([service, 'stop'], location=location)
    elif fallback is not None:
        run([fallback, 'stop'], location=location)


@contextlib.contextmanager
def owned_processes(receipt):
    paths = receipt.get('files', {})
    pending = []
    verified = set()
    try:
        for proc in Path('/proc').iterdir():
            if not proc.name.isdigit():
                continue
            try:
                if proc.stat().st_uid != os.getuid():
                    continue
                exe = Path(os.readlink(proc / 'exe').removesuffix(' (deleted)'))
                if exe == PREFIX / 'bin/ryoni-app':
                    raise RuntimeError('close the Ryoni app window first so unsaved work is not lost')
                if exe not in (PREFIX / 'bin/onid', PREFIX / 'bin/ryoni-service'):
                    continue
                if exe not in verified:
                    if digest(exe) != paths.get(str(exe)):
                        raise RuntimeError(f'running unowned/modified binary: {exe}; stop it explicitly first')
                    verified.add(exe)
                fd = os.pidfd_open(int(proc.name))
                try:
                    current = os.stat(proc / 'exe')
                    installed = exe.stat()
                    if (current.st_dev, current.st_ino) != (installed.st_dev, installed.st_ino):
                        raise RuntimeError(f'running replaced binary: {exe}; stop it explicitly first')
                except BaseException:
                    os.close(fd)
                    raise
                pending.append(fd)
            except (FileNotFoundError, ProcessLookupError, PermissionError):
                continue
        yield pending
    finally:
        for fd in pending:
            os.close(fd)


def stop_owned_processes(pending):
    for fd in pending:
        with contextlib.suppress(ProcessLookupError):
            signal.pidfd_send_signal(fd, signal.SIGTERM)
    for fd in pending:
        poll = select.poll()
        poll.register(fd, select.POLLIN)
        if not poll.poll(10000):
            raise RuntimeError('an owned Ryoni background process did not stop; files retained')


def remove_runit_supervision(directory):
    safe(directory)
    supervise = safe(directory / 'supervise')
    if supervise.exists():
        entries = list(supervise.iterdir())
        for path in entries:
            safe(path)
            info = path.stat()
            valid = info.st_uid == os.getuid()
            if path.name in ('control', 'ok'):
                valid = valid and stat.S_ISFIFO(info.st_mode)
            elif stat.S_ISREG(info.st_mode):
                if path.name == 'lock':
                    valid = valid and info.st_size == 0
                elif path.name == 'status':
                    valid = valid and info.st_size == 20
                elif path.name == 'pid':
                    valid = valid and path.read_bytes().strip().isdigit()
                elif path.name == 'stat':
                    valid = valid and path.read_bytes().strip() in (b'run', b'down', b'finish')
                else:
                    valid = False
            else:
                valid = False
            if not valid:
                raise RuntimeError(f'modified runit supervision file preserved: {path}')
        if not shutil.which('sv'):
            raise RuntimeError(f'sv is required to retire the user runit supervisor: {directory}')
        if run(['sv', 'status', directory], check=False, capture=True).returncode == 0:
            run(['sv', 'exit', directory])
        for path in entries:
            path.unlink(missing_ok=True)
        with contextlib.suppress(FileNotFoundError):
            supervise.rmdir()
    try:
        directory.rmdir()
    except FileNotFoundError:
        pass
    except OSError as error:
        raise RuntimeError(f'user files remain in {directory}; remove its user supervision manually after review') from error


class Transaction:
    def __init__(self, prefix):
        self.prefix = prefix
        self.journal = prefix / 'share/ryoni/.transaction.json'
        self.stage = Path(tempfile.mkdtemp(prefix='.ryoni-stage-', dir=prefix))
        self.entries = []
        self.dirs = []

    def save(self):
        atomic(self.journal, json_bytes({'stage': str(self.stage), 'entries': self.entries, 'dirs': self.dirs}))

    def put(self, path, source=None, data=None, mode=0o644):
        safe(path)
        missing = []
        parent = path.parent
        while not parent.exists():
            missing.append(str(parent))
            parent = parent.parent
        self.dirs.extend(reversed(missing))
        old = digest(path)
        backup = self.stage / str(len(self.entries))
        if old is not None:
            shutil.copy2(path, backup)
        new = hashlib.sha256(data).hexdigest() if data is not None else digest(source)
        self.entries.append({'path': str(path), 'backup': str(backup) if old else None,
                             'old': old, 'new': new})
        self.save()
        path.parent.mkdir(parents=True, exist_ok=True)
        if source is None:
            atomic(path, data, mode)
        else:
            copy_atomic(path, source, mode, new)
        return new

    def remove(self, path):
        old = digest(path)
        if old is None:
            return
        backup = self.stage / str(len(self.entries))
        shutil.copy2(path, backup)
        self.entries.append({'path': str(path), 'backup': str(backup), 'old': old, 'new': None})
        self.save()
        path.unlink()

    def finish(self):
        self.journal.unlink(missing_ok=True)
        shutil.rmtree(self.stage)


def recover(prefix):
    journal = prefix / 'share/ryoni/.transaction.json'
    if not journal.exists():
        return
    safe(journal)
    record = json.loads(journal.read_text())
    stage = safe(Path(record['stage']))
    if stage.parent != prefix or not stage.name.startswith('.ryoni-stage-'):
        raise RuntimeError('invalid rollback staging path')
    for entry in reversed(record['entries']):
        path = safe(Path(entry['path']))
        if not allowed(path):
            raise RuntimeError(f'invalid rollback destination: {path}')
        current = digest(path)
        if current == entry['old']:
            continue
        if current != entry['new']:
            raise RuntimeError(f'rollback conflict: {path}; backup retained at {stage}')
        if entry['backup']:
            backup = safe(Path(entry['backup']))
            if backup.parent != stage:
                raise RuntimeError(f'invalid rollback backup: {backup}')
            copy_atomic(path, backup, stat.S_IMODE(backup.stat().st_mode), entry['old'])
        else:
            path.unlink(missing_ok=True)
    journal.unlink()
    shutil.rmtree(stage)
    for name in reversed(record['dirs']):
        path = safe(Path(name))
        if allowed(path):
            with contextlib.suppress(OSError):
                path.rmdir()
    print('Recovered interrupted installation.')


def allowed(path):
    # Receipted app entries remain identifiable when XDG roots are relocated.
    suffixes = ('systemd/user/ryoni.service', 'autostart/ryoni.desktop',
                'service/ryoni/run', 'applications/ryoni.desktop', 'icons/hicolor/scalable/apps/ryoni.svg',
                'ryoku/first-login/ryoni')
    return path.is_relative_to(PREFIX) or any(path.parts[-len(Path(s).parts):] == Path(s).parts for s in suffixes)


def load_receipt():
    path = PREFIX / RECEIPT
    if not path.exists():
        return {'version': 1, 'prefix': str(PREFIX), 'files': {}, 'dirs': [], 'locations': []}
    safe(path)
    value = json.loads(path.read_text())
    if value.get('prefix') != str(PREFIX) or value.get('version') != 1:
        raise RuntimeError(f'incompatible receipt: {path}')
    for name in value['files']:
        if not allowed(safe(Path(name))):
            raise RuntimeError(f'invalid receipt path: {name}')
    return value


def runtime_preflight(payload):
    if platform.system() != 'Linux':
        raise RuntimeError('Ryoni supports Linux only')
    if not shutil.which('qs'):
        raise RuntimeError('missing runtime dependency: qs (Quickshell with Qt Quick/Wayland modules)')
    for name in BINARIES:
        path = payload / 'bin' / name
        if not path.is_file() or not os.access(path, os.X_OK):
            raise RuntimeError(f'payload is missing executable {path}')
    for name in ('desktop/shell.qml', 'qml/Lithic/qmldir', 'knowledge', 'browser', 'i18n'):
        if not (payload / 'share/ryoni' / name).exists():
            raise RuntimeError(f'incomplete runtime payload: share/ryoni/{name}')
    # ldd reports shared-library dependencies without installing a toolchain.
    if shutil.which('ldd'):
        for name in BINARIES:
            result = run(['ldd', payload / 'bin' / name], check=False, capture=True)
            output = result.stdout + result.stderr
            if 'not found' in output:
                raise RuntimeError(f'missing shared libraries for {name}:\n{output}')
    run([payload / 'bin/onid', 'version'], capture=True)
    missing = [name for name in ('bwrap', 'grim', 'slurp', 'wl-copy', 'wl-paste') if not shutil.which(name)]
    if missing:
        print('Optional capabilities unavailable until installed: ' + ', '.join(missing))


def payload_files(payload):
    files = {}
    for root in ('bin', 'share/ryoni', 'share/licenses/ryoni', 'share/icons/hicolor/scalable/apps'):
        base = payload / root
        if not base.exists():
            continue
        for path in base.rglob('*'):
            if path.is_symlink():
                raise RuntimeError(f'symlink in payload: {path}')
            if path.is_file():
                relative = path.relative_to(payload)
                if root == 'bin' and path.name not in BINARIES:
                    continue
                if str(relative) == RECEIPT or path.name.startswith('.transaction'):
                    continue
                destination = (xdg('XDG_DATA_HOME', '.local/share') / relative.relative_to('share')
                               if root == 'share/icons/hicolor/scalable/apps' else PREFIX / relative)
                files[destination] = (path, None, 0o755 if root == 'bin' else 0o644)
    return files


def desktop_exec(argv):
    # Desktop Entry Exec escaping is not shell escaping.
    return ' '.join('"' + str(a).replace('\\', '\\\\').replace('"', '\\"').replace('`', '\\`').replace('$', '\\$').replace('%', '%%') + '"' for a in argv)


def autostart_files(kind):
    config = xdg('XDG_CONFIG_HOME', '.config')
    data = xdg('XDG_DATA_HOME', '.local/share')
    exe = PREFIX / 'bin/ryoni-service'
    files = {}
    desktop = ('[Desktop Entry]\nType=Application\nName=Ryoni\nComment=Independent desktop assistant\n'
               f'Exec={desktop_exec([PREFIX / "bin/ryoni-app"])}\nIcon=ryoni\nTerminal=false\nCategories=Utility;\n')
    files[data / 'applications/ryoni.desktop'] = (None, desktop.encode(), 0o644)
    if kind == 'systemd':
        # systemd specifiers and environment expansion must remain literal.
        quoted = '"' + str(exe).replace('\\', '\\\\').replace('"', '\\"').replace('%', '%%').replace('$', '$$') + '"'
        unit = ('[Unit]\nDescription=Ryoni standalone desktop service\nAfter=graphical-session.target\nPartOf=graphical-session.target\n\n'
                f'[Service]\nType=simple\nExecStart={quoted} daemon\nRestart=on-failure\nRestartSec=2\n\n'
                '[Install]\nWantedBy=default.target\n')
        files[config / 'systemd/user/ryoni.service'] = (None, unit.encode(), 0o644)
        # Login starts the user unit through XDG, avoiding unreceipted symlinks
        # from systemctl enable and waiting for the graphical session environment.
        session = PREFIX / 'bin/ryoni-session-start'
        names = ' '.join((*CONTEXT_ENV, 'DISPLAY', 'WAYLAND_DISPLAY', 'XDG_CURRENT_DESKTOP', 'XDG_SESSION_TYPE', 'XDG_SESSION_ID', 'HYPRLAND_INSTANCE_SIGNATURE', 'NIRI_SOCKET', 'PATH'))
        starter = '#!/bin/sh\nset -eu\nsystemctl --user import-environment ' + names + '\nexec systemctl --user start ryoni.service\n'
        files[session] = (None, starter.encode(), 0o755)
        entry = f'[Desktop Entry]\nType=Application\nName=Ryoni service\nExec={desktop_exec([session])}\nTerminal=false\nX-GNOME-Autostart-enabled=true\n'
        files[config / 'autostart/ryoni.desktop'] = (None, entry.encode(), 0o644)
    elif kind == 'xdg':
        entry = f'[Desktop Entry]\nType=Application\nName=Ryoni service\nExec={desktop_exec([exe, "start"])}\nTerminal=false\nX-GNOME-Autostart-enabled=true\n'
        files[config / 'autostart/ryoni.desktop'] = (None, entry.encode(), 0o644)
    elif kind == 'runit':
        entry = '#!/bin/sh\nexec ' + shlex.quote(str(exe)) + ' daemon\n'
        files[config / 'service/ryoni/run'] = (None, entry.encode(), 0o755)
    return files


def select_harnesses(onid, requested, yes):
    selected = [item.strip() for group in requested for item in group.split(',') if item.strip()]
    if selected == ['none'] or (not selected and (yes or not sys.stdin.isatty())):
        return []
    result = run([onid, 'harnesses'], capture=True)
    value = json.loads(result.stdout)
    rows = value.get('harnesses', [])
    detected = [row['id'] for row in rows if row.get('installed')]
    if not selected and not yes and sys.stdin.isatty():
        print('Detected harnesses: ' + (', '.join(detected) or '(none)'))
        answer = input('Connect which harness IDs? [none; comma-separated or all]: ')
        selected = [item.strip() for item in answer.split(',') if item.strip()]
    if selected == ['all']:
        return detected
    if selected in ([], [''], ['none']):
        return []
    if 'all' in selected or 'none' in selected:
        raise RuntimeError('all/none cannot be combined with harness IDs')
    known = {row['id']: row for row in rows}
    for name in selected:
        if name not in known or not known[name].get('installed'):
            raise RuntimeError(f'harness not installed or not registered: {name}')
    return list(dict.fromkeys(selected))


def extract_archive(args, target):
    if not args.sha256 or len(args.sha256) != 64:
        raise RuntimeError('--archive requires --sha256 HEX from the matching official release checksums')
    archive = safe(Path(args.archive).absolute())
    if digest(archive) != args.sha256.lower():
        raise RuntimeError('archive SHA-256 does not match; nothing installed')
    with tarfile.open(archive) as tar:
        for member in tar.getmembers():
            path = Path(member.name)
            if path.is_absolute() or '..' in path.parts or not (member.isfile() or member.isdir()):
                raise RuntimeError(f'unsafe archive member: {member.name}')
        for member in tar.getmembers():
            destination = safe(target / member.name)
            if member.isdir():
                destination.mkdir(parents=True, exist_ok=True)
            else:
                destination.parent.mkdir(parents=True, exist_ok=True)
                with tar.extractfile(member) as src, destination.open('xb') as dst:
                    shutil.copyfileobj(src, dst)
                destination.chmod(0o755 if member.mode & 0o111 else 0o644)
    if not (target / 'bin').is_dir():
        children = list(target.iterdir())
        if len(children) != 1 or not children[0].is_dir() or children[0].is_symlink():
            raise RuntimeError('archive must contain one payload directory or a flat bin/share payload')
        target = safe(children[0])
    return target


def install(args):
    old = load_receipt()
    locations = locations_for(old)
    ensure_app_closed(locations)
    for location in locations:
        broker_preflight(location)
    with tempfile.TemporaryDirectory(prefix='ryoni-build-') as temp:
        temp = Path(temp)
        if args.archive:
            payload = extract_archive(args, temp)
        elif args.source or not args.payload:
            if not args.checkout:
                raise RuntimeError('--source requires a source checkout')
            payload = temp / 'payload'
            run(['sh', Path(args.checkout) / 'scripts/build.sh', payload])
        else:
            payload = safe(Path(args.payload).absolute())
        runtime_preflight(payload)
        selected = select_harnesses(payload / 'bin/onid', args.harness, args.yes)
        kind = args.autostart
        if kind == 'auto':
            available = shutil.which('systemctl') and run(['systemctl', '--user', 'show-environment'], check=False, capture=True).returncode == 0
            kind = 'systemd' if available else 'xdg'
        if kind == 'systemd' and not shutil.which('systemctl'):
            raise RuntimeError('--autostart systemd requires systemctl and a user manager')
        if kind == 'runit' and not shutil.which('sv'):
            raise RuntimeError('--autostart runit requires sv and a per-user runsvdir')
        desired = payload_files(payload)
        desired.update(autostart_files(kind))
        # Always install the current lifecycle implementation alongside prebuilt binaries.
        desired[PREFIX / 'share/ryoni/lifecycle.py'] = (Path(__file__).absolute(), None, 0o644)
        wrapper = '#!/bin/sh\nexec python3 ' + shlex.quote(str(PREFIX / 'share/ryoni/lifecycle.py')) + ' uninstall --prefix ' + shlex.quote(str(PREFIX)) + ' "$@"\n'
        desired[PREFIX / 'bin/ryoni-uninstall'] = (None, wrapper.encode(), 0o755)
        for path in set(desired) | {Path(p) for p in old['files']}:
            current = digest(path)
            if current is not None and (current != old['files'].get(str(path)) or
                    (str(path) in old.get('modes', {}) and stat.S_IMODE(path.stat().st_mode) != old['modes'][str(path)])):
                raise RuntimeError(f'owned-file conflict (preserved): {path}')
        with owned_processes(old) as processes:
            for location in locations:
                service_stop(old, location=location)
            stop_owned_processes(processes)
        tx = Transaction(PREFIX)
        try:
            files = {}
            for path, (source, data, mode) in desired.items():
                files[str(path)] = tx.put(path, source, data, mode)
            for name in old['files'].keys() - files.keys():
                tx.remove(Path(name))
                if Path(name).parts[-3:] == ('service', 'ryoni', 'run'):
                    remove_runit_supervision(Path(name).parent)
            current_location = {k: os.environ[k] for k in CONTEXT_ENV if os.environ.get(k)}
            locations = old.get('locations', [])
            if isinstance(locations, dict):
                locations = [locations]
            if current_location not in locations:
                locations.append(current_location)
            receipt = {'version': 1, 'prefix': str(PREFIX), 'files': files,
                       'modes': {str(p): mode for p, (_, _, mode) in desired.items()},
                       'dirs': list(dict.fromkeys(old.get('dirs', []) + tx.dirs)), 'autostart': kind,
                       'locations': locations}
            tx.put(PREFIX / RECEIPT, data=json_bytes(receipt), mode=0o600)
            tx.finish()
        except BaseException:
            recover(PREFIX)
            raise
        # Connections have their own transactional receipts. Keep payload + receipt on
        # connection failure, so offline retirement can undo every completed integration.
        if selected:
            run([PREFIX / 'bin/onid', 'integrate', *selected])
            if 'hermes' in selected:
                print('Hermes: review plugin, then run `hermes plugins enable ryoku-oni` and restart Hermes.')
        if kind == 'systemd':
            run(['systemctl', '--user', 'daemon-reload'])
        if not args.no_start:
            if kind == 'systemd':
                run([PREFIX / 'bin/ryoni-session-start'])
            else:
                run([PREFIX / 'bin/ryoni-service', 'start'])
        print(f'Installed Ryoni in {PREFIX}; autostart={kind}; harnesses={",".join(selected) or "none"}.')
        if kind == 'runit':
            print(f'Enable your user runsvdir on {xdg("XDG_CONFIG_HOME", ".config") / "service"}; no root service was changed.')
        print(f'Add {PREFIX / "bin"} to PATH if needed. Data preserved on update/reinstall.')


def purge_data(locations=None):
    locations = locations_for({}) if locations is None else locations
    ensure_app_closed(locations)
    roots = set()
    settings_paths = set()
    for location in locations:
        config = context_xdg(location, 'XDG_CONFIG_HOME', '.config')
        data = context_xdg(location, 'XDG_DATA_HOME', '.local/share')
        state = context_xdg(location, 'XDG_STATE_HOME', '.local/state')
        roots.update((config / 'ryoku/oni', data / 'ryoku/oni', state / 'ryoku/oni',
                      data / 'ryoku/ryoni', state / 'ryoku/ryoni.json', state / 'ryoku/rashin.json',
                      runtime_dir(location, 'onid'), runtime_dir(location, 'ryoni')))
        if location.get('XDG_RUNTIME_DIR'):
            roots.add(safe(Path(location['XDG_RUNTIME_DIR']) / 'ryoni-app'))
        settings_paths.add(config / 'ryoku/shell.json')
        marker = state / 'ryoku/first-login/ryoni'
        safe(marker)
        if marker.exists() and (not marker.is_file() or marker.stat().st_size != 0):
            raise RuntimeError(f'legacy first-login marker was modified; preserved: {marker}')
        roots.add(marker)
    # Preflight every historical and current root before erasing anything,
    # including keyring entries. One authored worktree protects Kura everywhere.
    for root in roots:
        safe(root)
        if root.exists() and root.stat().st_uid != os.getuid():
            raise RuntimeError(f'purge root belongs to another user: {root}')
        if root.is_dir():
            worktree = next(root.rglob('.git'), None)
            if worktree is not None:
                raise RuntimeError(f'purge preserves authored git worktrees; move/remove with git worktree first: {worktree.parent}')
    settings = {}
    for path in settings_paths:
        safe(path)
        if path.exists():
            before = path.read_bytes()
            value = json.loads(before)
            if 'oni' in value:
                del value['oni']
                settings[path] = (before, json_bytes(value), stat.S_IMODE(path.stat().st_mode))
    clear_keyring()
    for path, (before, data, mode) in settings.items():
        if path.read_bytes() != before:
            raise RuntimeError(f'shell settings changed while purging; preserved: {path}')
        atomic(path, data, mode)
    for root in roots:
        if root.is_dir():
            shutil.rmtree(root)  # fd-based rmtree never follows nested symlinks.
        elif root.exists():
            root.unlink()


def clear_keyring():
    # Only this application's remembered-unlock entries. Never a broad clear.
    followup = 'Unlock the user session keyring, then retry --purge --yes. App-scoped check: /usr/bin/secret-tool clear service dev.ryoku.oni'
    if not os.environ.get('DBUS_SESSION_BUS_ADDRESS'):
        raise RuntimeError('session keyring unavailable; Ryoni state was preserved. ' + followup)
    secret_tool = Path('/usr/bin/secret-tool')
    if not secret_tool.exists():
        raise RuntimeError('secret-tool missing; Ryoni state was preserved. ' + followup)
    result = run([secret_tool, 'clear', 'service', 'dev.ryoku.oni'], check=False, capture=True)
    if result.returncode not in (0, 1) or result.stderr.strip():
        raise RuntimeError('could not clear Ryoni remembered-unlock entries; state was preserved. ' + followup)


def legacy_candidates(args, receipt, locations):
    if args.legacy_rashin and not args.legacy:
        raise RuntimeError('--legacy-rashin requires --legacy and explicit candidate confirmation')
    names = (*LEGACY_BINS, 'rashin') if args.legacy_rashin else LEGACY_BINS
    candidates = {PREFIX / 'bin' / name for name in names}
    desktop_names = ('ryoni', 'dev.ryoku.oni', 'ryoku-oni', 'rashin') if args.legacy_rashin else ('ryoni', 'dev.ryoku.oni', 'ryoku-oni')
    for name in desktop_names:
        candidates.add(PREFIX / 'share/applications' / (name + '.desktop'))
        candidates.add(PREFIX / 'share/icons/hicolor/scalable/apps' / (name + '.svg'))
    markers = {context_xdg(loc, 'XDG_STATE_HOME', '.local/state') / 'ryoku/first-login/ryoni' for loc in locations}
    if args.legacy:
        if any(PREFIX.is_relative_to(Path(root)) for root in ('/usr', '/etc', '/bin', '/sbin', '/lib', '/lib64')):
            raise RuntimeError('--legacy never removes system/package prefix files')
        if os.getuid() == 0 and not PREFIX.is_relative_to(Path.home()):
            raise RuntimeError('--legacy as root is restricted to the chosen HOME user prefix')
        candidates.update(markers)
    selected, errors = {}, []
    for path in sorted(candidates):
        if str(path) in receipt['files'] or (not path.exists() and not path.is_symlink()):
            continue
        if not args.legacy:
            errors.append(f'unreceipted legacy file preserved: {path}; review --legacy --yes to remove named user-prefix files')
            continue
        try:
            safe(path)
            info = path.stat()
            if not stat.S_ISREG(info.st_mode) or info.st_uid != os.getuid():
                raise RuntimeError(f'legacy candidate is not a user-owned regular file: {path}')
            if path in markers and info.st_size:
                raise RuntimeError(f'legacy first-login marker was modified: {path}')
            selected[str(path)] = (digest(path), stat.S_IMODE(info.st_mode))
        except (OSError, RuntimeError) as error:
            errors.append(str(error))
    if selected:
        print('Legacy removal candidates (no other prefix files will be removed):', flush=True)
        for path in selected:
            print('  ' + path, flush=True)
        if not args.yes and (not sys.stdin.isatty() or input('Remove exactly these files after offline retirement? Type LEGACY: ') != 'LEGACY'):
            raise RuntimeError('legacy cleanup cancelled; --legacy --yes explicitly confirms the listed paths')
    return selected, errors


def uninstall(args):
    if args.purge and not args.yes:
        if not sys.stdin.isatty() or input('Delete ALL Ryoni state, history, Kura secrets and app settings? Authored git worktrees block purge. Type PURGE: ') != 'PURGE':
            raise RuntimeError('purge cancelled; use --purge --yes for explicit noninteractive deletion')
    receipt = load_receipt()
    locations = locations_for(receipt)
    ensure_app_closed(locations)
    for location in locations:
        broker_preflight(location)
    legacy, errors = legacy_candidates(args, receipt, locations)
    tools = safe(Path(args.tools).absolute()) if args.tools else None
    with tempfile.TemporaryDirectory(prefix='ryoni-retire-') as temporary:
        onid = PREFIX / 'bin/onid'
        service = PREFIX / 'bin/ryoni-service'
        def owned_tool(path):
            try:
                return path if path.exists() and digest(path) == receipt['files'].get(str(path)) else None
            except RuntimeError:
                return None
        cleanup_onid = owned_tool(onid)
        cleanup_service = owned_tool(service)
        if tools:
            cleanup_onid = cleanup_onid or (tools / 'onid' if (tools / 'onid').is_file() else None)
            cleanup_service = cleanup_service or (tools / 'ryoni-service' if (tools / 'ryoni-service').is_file() else None)
        # Source uninstall can retire legacy integrations without relying on a
        # running daemon or deleting files owned by a distro package.
        if cleanup_onid is None and args.checkout:
            if not shutil.which('go'):
                raise RuntimeError('legacy cleanup needs Go from source, or --tools DIR from a verified prebuilt release')
            cleanup_onid = Path(temporary) / 'onid'
            run(['go', '-C', args.checkout, 'build', '-mod=mod', '-o', cleanup_onid, './cmd/onid'])
        if cleanup_service is None and args.checkout:
            if not shutil.which('go'):
                raise RuntimeError('legacy browser cleanup needs Go from source, or --tools DIR from a verified prebuilt release')
            cleanup_service = Path(temporary) / 'ryoni-service'
            run(['go', '-C', str(Path(args.checkout) / 'desktop/runtime'), 'build', '-mod=mod', '-o', cleanup_service, '.'])
        try:
            with owned_processes(receipt) as processes:
                for location in locations:
                    service_stop(receipt, cleanup_service, location=location)
                stop_owned_processes(processes)
        except (RuntimeError, subprocess.SubprocessError) as e:
            raise RuntimeError(f'stop failed; installed files retained: {e}') from e
        for location in locations:
            if cleanup_onid:
                result = run([cleanup_onid, 'retire'], check=False, location=location)
                if result.returncode:
                    errors.append(f'harness cleanup failed (exit {result.returncode}); conflicts above preserved')
            if cleanup_service:
                result = run([cleanup_service, 'browser', 'remove'], check=False, location=location)
                if result.returncode:
                    errors.append(f'browser cleanup failed (exit {result.returncode})')
        if not cleanup_onid and (receipt['files'] or (xdg('XDG_STATE_HOME', '.local/state') / 'ryoku/oni').exists()):
            errors.append('no trusted offline retirement tool; supply --tools DIR from a verified release')
    if not errors:
        for name, (sha, mode) in legacy.items():
            receipt['files'][name] = sha
            receipt.setdefault('modes', {})[name] = mode
    # Check every owned file before removal so an early cleanup executable is
    # retained even when a later modified asset needs a manual conflict resolution.
    existing = {}
    kept = {}
    for name, sha in receipt['files'].items():
        try:
            current = digest(Path(name))
            if current is not None:
                existing[name] = sha
                if current != sha or (name in receipt.get('modes', {}) and stat.S_IMODE(Path(name).stat().st_mode) != receipt['modes'][name]):
                    errors.append(f'modified file preserved: {name}')
                    kept[name] = sha
        except (OSError, RuntimeError) as e:
            errors.append(str(e))
            kept[name] = sha
    retry = {str(onid), str(service), str(PREFIX / 'share/ryoni/lifecycle.py'), str(PREFIX / 'bin/ryoni-uninstall')}
    for name in existing.keys() - kept.keys() - retry:
        try:
            Path(name).unlink()
        except OSError as e:
            errors.append(str(e))
            kept[name] = existing[name]
    for name in existing.keys() - kept.keys():
        path = Path(name)
        if path.parts[-3:] == ('service', 'ryoni', 'run'):
            try:
                remove_runit_supervision(path.parent)
            except (OSError, RuntimeError, subprocess.SubprocessError) as error:
                errors.append(str(error))
    if args.purge and not errors:
        try:
            purge_data(locations)
        except (OSError, RuntimeError, ValueError, subprocess.SubprocessError) as e:
            errors.append(str(e))
    for name in existing.keys() & retry - kept.keys():
        if errors:
            kept[name] = existing[name]
        else:
            try:
                Path(name).unlink()
            except OSError as e:
                errors.append(str(e))
                kept[name] = existing[name]
    receipt['files'] = kept
    if kept or errors:
        atomic(PREFIX / RECEIPT, json_bytes(receipt))
    else:
        (PREFIX / RECEIPT).unlink(missing_ok=True)
    for name in reversed(receipt.get('dirs', [])):
        path = safe(Path(name))
        if allowed(path):
            with contextlib.suppress(OSError):
                path.rmdir()
    if receipt.get('autostart') == 'systemd' and shutil.which('systemctl'):
        run(['systemctl', '--user', 'daemon-reload'], check=False)
    if errors:
        raise RuntimeError('\n'.join(errors))
    print('Uninstalled Ryoni. ' + ('Ryoni data purged.' if args.purge else 'Data and Kura preserved; use --purge --yes to erase explicitly.'))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    sub = parser.add_subparsers(dest='action', required=True)
    for action in ('install', 'uninstall'):
        p = sub.add_parser(action)
        p.add_argument('--prefix', default=str(Path.home() / '.local'), help='per-user install prefix (default ~/.local)')
        p.add_argument('--yes', action='store_true', help='noninteractive; confirms only explicitly requested --purge/--legacy deletion')
        if action == 'install':
            p.add_argument('--checkout', help=argparse.SUPPRESS)
            p.add_argument('--source', action='store_true', help='build all six binaries from checkout (Go/C/C++ development dependencies required)')
            p.add_argument('--from', dest='payload', help='install complete extracted prebuilt payload without compiler or root')
            p.add_argument('--archive', help='install local official release tar archive after SHA-256 verification')
            p.add_argument('--sha256', help='expected archive digest from matching official release checksums')
            p.add_argument('--harness', action='append', default=[], help='registered IDs, comma-separated/repeated; all means detected only; none is noninteractive default')
            p.add_argument('--autostart', choices=('auto', 'systemd', 'xdg', 'runit', 'none'), default='auto')
            p.add_argument('--no-start', action='store_true', help='install autostart but do not start daemon now')
        else:
            p.add_argument('--checkout', help=argparse.SUPPRESS)
            p.add_argument('--tools', help='trusted verified release bin directory for manifest-free legacy cleanup')
            p.add_argument('--purge', action='store_true', help='explicitly erase Ryoni state, Kura and app settings; never external projects')
            p.add_argument('--legacy', action='store_true', help='list and confirm removal of unreceipted product-named files in this user prefix; never system package files')
            p.add_argument('--legacy-rashin', action='store_true', help='with --legacy, explicitly include the old prefix/bin/rashin alias in candidate confirmation')
    args = parser.parse_args()
    global PREFIX
    PREFIX = safe(Path(args.prefix).absolute())
    if PREFIX in (Path('/usr'), Path('/usr/local'), Path('/etc'), Path.home()):
        raise RuntimeError('choose a dedicated user prefix (normally ~/.local), not a system/home root')
    if os.environ.get('ONI_SESSION'):
        raise RuntimeError('run installation/retirement outside a harness session')
    # Refuse a foreign/embedded broker before even creating an install prefix.
    broker_preflight()
    ensure_app_closed(locations_for(load_receipt()))
    PREFIX.mkdir(parents=True, exist_ok=True)
    lockroot = Path(os.environ.get('XDG_RUNTIME_DIR', '/tmp'))
    safe(lockroot)
    lockroot.mkdir(parents=True, exist_ok=True)
    lock = lockroot / f'.ryoni-install-{os.getuid()}-{hashlib.sha256(str(PREFIX).encode()).hexdigest()[:16]}.lock'
    safe(lock)
    with lock.open('a') as f:
        if os.fstat(f.fileno()).st_uid != os.getuid():
            raise RuntimeError('installer lock belongs to another user')
        os.fchmod(f.fileno(), 0o600)
        fcntl.flock(f, fcntl.LOCK_EX)
        ensure_app_closed(locations_for(load_receipt()))
        recover(PREFIX)
        if args.action == 'install':
            if sum(bool(v) for v in (args.source, args.archive)) > 1:
                raise RuntimeError('--source and --archive are mutually exclusive')
            install(args)
        else:
            uninstall(args)


if __name__ == '__main__':
    def interrupted(_signum, _frame):
        raise KeyboardInterrupt()
    signal.signal(signal.SIGTERM, interrupted)
    try:
        main()
    except (OSError, RuntimeError, ValueError, subprocess.SubprocessError, tarfile.TarError, KeyboardInterrupt) as error:
        print(f'Ryoni: {error}', file=sys.stderr)
        sys.exit(1)
