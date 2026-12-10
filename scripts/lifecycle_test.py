#!/usr/bin/env python3
"""Isolated lifecycle behavior gates. No network, live services or user keyring."""
import argparse
import hashlib
import importlib.util
import io
import json
import os
from pathlib import Path
import shutil
import socket
import subprocess
import sys
import tarfile
import tempfile
import unittest
from unittest import mock

HERE = Path(__file__).resolve().parent
spec = importlib.util.spec_from_file_location('lifecycle', HERE / 'lifecycle.py')
life = importlib.util.module_from_spec(spec)
spec.loader.exec_module(life)


class Lifecycle(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory(prefix='ryoni lifecycle ')
        self.addCleanup(self.temp.cleanup)
        self.root = Path(self.temp.name)
        self.home = self.root / 'home with spaces'
        self.prefix = self.home / '.local install'
        self.payload = self.root / 'release payload'
        self.bin = self.root / 'test tools'
        self.bin.mkdir()
        self.env = {'HOME': str(self.home), 'PATH': str(self.bin),
                    'XDG_CONFIG_HOME': str(self.home / 'relocated config'),
                    'XDG_STATE_HOME': str(self.home / 'relocated state'),
                    'XDG_DATA_HOME': str(self.home / 'relocated data'),
                    'XDG_RUNTIME_DIR': str(self.home / 'runtime'), 'LANG': 'C.UTF-8'}
        for name in ('XDG_CONFIG_HOME', 'XDG_STATE_HOME', 'XDG_DATA_HOME', 'XDG_RUNTIME_DIR'):
            Path(self.env[name]).mkdir(parents=True)
        self.env['TMPDIR'] = str(self.root / 'private tmp')
        Path(self.env['TMPDIR']).mkdir()
        self.patch = mock.patch.dict(os.environ, self.env, clear=True)
        self.patch.start()
        self.addCleanup(self.patch.stop)
        life.PREFIX = self.prefix
        self.tool('qs', '#!/bin/sh\nexit 0\n')
        self.tool('sv', '#!/bin/sh\nexit 0\n')
        self.tool('systemctl', '#!/bin/sh\nexit 0\n')
        self.tool('ldd', '#!/bin/sh\nexit 0\n')
        fixture = '''import json, os, pathlib, sys
home = pathlib.Path(os.environ['HOME'])
with (home / 'calls.jsonl').open('a') as f:
    f.write(json.dumps([pathlib.Path(sys.argv[0]).name, *sys.argv[1:]]) + '\\n')
name = pathlib.Path(sys.argv[0]).name
if name == 'onid':
    ids = ['claude', 'codex', 'omp', 'pi', 'hermes', 'custom']
    if sys.argv[1] == 'harnesses':
        print(json.dumps({'harnesses': [{'id': i, 'installed': True} for i in ids]}))
    elif sys.argv[1] == 'integrate':
        for i in sys.argv[2:]:
            (home / ('hook-' + i)).write_text('owned')
        if os.environ.get('FAIL_CONNECT'):
            sys.exit(7)
    elif sys.argv[1] == 'retire':
        if os.environ.get('FAIL_RETIRE'):
            sys.exit(8)
        for p in home.glob('hook-*'):
            p.unlink()
if name == 'ryoni-service' and sys.argv[1] == 'stop' and os.environ.get('FAIL_STOP'):
    sys.exit(9)
'''
        for name in life.BINARIES:
            self.put(self.payload / 'bin' / name, '#!' + sys.executable + '\n' + fixture, 0o755)
        for name in ('desktop/shell.qml', 'qml/Lithic/qmldir', 'browser/manifest.json', 'i18n/en.json', 'knowledge/wiki/Oni.md'):
            self.put(self.payload / 'share/ryoni' / name, 'payload ' + name)
        self.put(self.payload / 'share/licenses/ryoni/NOTICE', 'third-party notices')
        self.put(self.payload / 'share/icons/hicolor/scalable/apps/ryoni.svg', '<svg/>')
        self.marker = Path(self.env['XDG_DATA_HOME']) / 'ryoku/oni/kura/kura.db'
        self.put(self.marker, 'sealed user data')
        self.shell = Path(self.env['XDG_CONFIG_HOME']) / 'ryoku/shell.json'
        self.put(self.shell, json.dumps({'oni': {'on': False}, 'other': {'keep': True}}))

    def put(self, path, value, mode=0o644):
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(value)
        path.chmod(mode)

    def tool(self, name, value):
        self.put(self.bin / name, value, 0o755)

    def cli(self, action, *flags, ok=True, extra=None, fake_keyring=True):
        env = os.environ.copy()
        env.update(extra or {})
        # Successful purge cases replace only the keyring boundary; the real
        # filesystem/CLI lifecycle still runs in the child with isolated HOME.
        if fake_keyring:
            launcher = ('import importlib.util,sys; '
                        's=importlib.util.spec_from_file_location("lifecycle_fixture",sys.argv[1]); '
                        'm=importlib.util.module_from_spec(s); s.loader.exec_module(m); '
                        'sys.argv=sys.argv[1:]; m.clear_keyring=lambda:None; m.main()')
            args = [sys.executable, '-c', launcher, str(HERE / 'lifecycle.py')]
        else:
            args = [sys.executable, str(HERE / 'lifecycle.py')]
        args += [action, '--prefix', str(self.prefix)]
        if action == 'install':
            args += ['--from', str(self.payload), '--autostart', 'none', '--no-start', '--yes']
        else:
            args += ['--tools', str(self.payload / 'bin')]
        result = subprocess.run(args + list(flags), env=env, capture_output=True, text=True, timeout=10)
        if ok:
            self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
        else:
            self.assertNotEqual(result.returncode, 0, result.stdout + result.stderr)
        return result

    def test_install_update_default_uninstall_twice_and_reinstall(self):
        self.cli('install', '--harness', 'all')
        for name in life.BINARIES:
            self.assertEqual((self.prefix / 'bin' / name).read_bytes(), (self.payload / 'bin' / name).read_bytes())
        self.assertTrue((self.home / 'hook-custom').exists())
        self.put(self.payload / 'share/ryoni/desktop/shell.qml', 'updated')
        self.cli('install', '--harness', 'none')
        self.assertEqual((self.prefix / 'share/ryoni/desktop/shell.qml').read_text(), 'updated')
        self.cli('uninstall')
        self.cli('uninstall')
        self.assertFalse((self.prefix / 'bin/onid').exists())
        self.assertFalse((self.home / 'hook-custom').exists())
        self.assertEqual(self.marker.read_text(), 'sealed user data')
        self.assertTrue(json.loads(self.shell.read_text())['other']['keep'])
        self.cli('install')
        self.assertTrue((self.prefix / 'bin/ryoni-uninstall').exists())

    def test_purge_requires_explicit_confirmation_then_reinstall(self):
        self.cli('install')
        self.cli('uninstall', '--purge', ok=False)
        self.assertTrue((self.prefix / 'bin/onid').exists())
        self.assertTrue(self.marker.exists())
        self.cli('uninstall', '--purge', '--yes')
        self.assertFalse(self.marker.exists())
        self.assertEqual(json.loads(self.shell.read_text()), {'other': {'keep': True}})
        self.cli('uninstall', '--purge', '--yes')
        self.cli('install')
        self.assertTrue((self.prefix / 'bin/onid').exists())

    def test_modified_payload_preserved_other_files_removed_retry_tools_retained(self):
        self.cli('install', '--harness', 'claude')
        changed = self.prefix / 'share/ryoni/desktop/shell.qml'
        changed.write_text('my customization')
        result = self.cli('uninstall', ok=False)
        self.assertIn('modified file preserved', result.stderr)
        self.assertEqual(changed.read_text(), 'my customization')
        self.assertTrue((self.prefix / 'bin/onid').exists())
        self.assertFalse((self.prefix / 'bin/ryoni-app').exists())
        self.assertFalse((self.home / 'hook-claude').exists())
        self.cli('install', ok=False)
        changed.unlink()
        self.cli('uninstall')
        self.cli('install')

    def test_unowned_destination_and_symlink_are_never_replaced(self):
        app = self.prefix / 'bin/ryoni-app'
        self.put(app, 'unrelated package file')
        self.cli('install', ok=False)
        self.assertEqual(app.read_text(), 'unrelated package file')
        app.unlink()
        other = self.root / 'keep'
        self.put(other, 'private')
        app.symlink_to(other)
        self.cli('install', ok=False)
        self.assertEqual(other.read_text(), 'private')

    def test_connection_failure_leaves_receipt_and_offline_cleanup_available(self):
        self.cli('install', '--harness', 'claude', extra={'FAIL_CONNECT': '1'}, ok=False)
        self.assertTrue((self.prefix / life.RECEIPT).exists())
        self.assertTrue((self.home / 'hook-claude').exists())
        self.cli('uninstall')
        self.assertFalse((self.home / 'hook-claude').exists())

    def test_stop_failure_prevents_removal(self):
        self.cli('install')
        self.cli('uninstall', extra={'FAIL_STOP': '1'}, ok=False)
        self.assertTrue((self.prefix / 'bin/onid').exists())
        self.assertTrue(self.marker.exists())

    def test_legacy_broker_is_not_stolen_and_no_prefix_created(self):
        path = Path(self.env['XDG_RUNTIME_DIR']) / 'onid/start.sock'
        path.parent.mkdir()
        with socket.socket(socket.AF_UNIX, socket.SOCK_STREAM) as broker:
            broker.bind(str(path))
            broker.listen()
            result = self.cli('install', ok=False)
            self.assertIn('legacy/foreign Oni broker', result.stderr)
            self.assertTrue(path.exists())
            self.assertFalse(self.prefix.exists())

    def test_transaction_rollback_restores_previous_bytes_and_mode(self):
        self.prefix.mkdir(parents=True)
        target = self.prefix / 'bin/onid'
        self.put(target, 'old executable', 0o700)
        tx = life.Transaction(self.prefix)
        tx.put(target, data=b'new executable', mode=0o755)
        tx.put(self.prefix / 'share/ryoni/new', data=b'new file')
        life.recover(self.prefix)
        self.assertEqual(target.read_text(), 'old executable')
        self.assertEqual(target.stat().st_mode & 0o777, 0o700)
        self.assertFalse((self.prefix / 'share/ryoni/new').exists())

    def test_archive_checksum_and_traversal_rejected(self):
        archive = self.root / 'bad.tar'
        with tarfile.open(archive, 'w') as tar:
            info = tarfile.TarInfo('../outside')
            info.size = 4
            tar.addfile(info, io.BytesIO(b'evil'))
        self.cli('install', '--archive', str(archive), '--sha256', '0' * 64, ok=False)
        self.cli('install', '--archive', str(archive), '--sha256', hashlib.sha256(archive.read_bytes()).hexdigest(), ok=False)
        self.assertFalse((self.root / 'outside').exists())
        self.assertFalse((self.prefix / 'bin/onid').exists())

    def test_valid_archive_installs_without_build_tools(self):
        archive = self.root / 'release.tar'
        with tarfile.open(archive, 'w') as tar:
            tar.add(self.payload, arcname='ryoni-linux-amd64')
        self.cli('install', '--archive', str(archive), '--sha256', hashlib.sha256(archive.read_bytes()).hexdigest())
        self.assertTrue((self.prefix / 'share/ryoni/knowledge/wiki/Oni.md').exists())
        self.assertTrue((Path(self.env['XDG_DATA_HOME']) / 'icons/hicolor/scalable/apps/ryoni.svg').exists())
        self.cli('uninstall')
        self.cli('install', '--archive', str(archive), '--sha256', hashlib.sha256(archive.read_bytes()).hexdigest())

    def test_authored_worktree_blocks_purge_without_deleting_kura(self):
        self.cli('install')
        gitfile = self.marker.parent.parent / 'chats/work/.git'
        self.put(gitfile, 'gitdir: /external/repo/.git/worktrees/chat')
        self.cli('uninstall', '--purge', '--yes', ok=False)
        self.assertTrue(self.marker.exists())
        self.assertTrue(gitfile.exists())
        self.assertIn('oni', json.loads(self.shell.read_text()))

    def test_relocated_harness_contexts_are_retired_even_after_environment_changes(self):
        old = str(self.home / 'old config with spaces')
        new = str(self.home / 'new config with spaces')
        self.cli('install', '--harness', 'claude', extra={'CLAUDE_CONFIG_DIR': old})
        receipt = json.loads((self.prefix / life.RECEIPT).read_text())
        self.assertTrue(any(ctx.get('CLAUDE_CONFIG_DIR') == old for ctx in receipt['locations']))
        with mock.patch.object(life, 'run', wraps=life.run) as called:
            with mock.patch.dict(os.environ, {'CLAUDE_CONFIG_DIR': new}):
                life.uninstall(argparse.Namespace(purge=False, yes=True, tools=str(self.payload / 'bin'), checkout=None, legacy=False, legacy_rashin=False))
        contexts = [call.kwargs['location'] for call in called.call_args_list if 'location' in call.kwargs]
        self.assertTrue(any(ctx.get('CLAUDE_CONFIG_DIR') == old for ctx in contexts))
        self.assertTrue(any(ctx.get('CLAUDE_CONFIG_DIR') == new for ctx in contexts))

    def test_autostart_modes_are_owned_and_removed_with_spaces(self):
        for kind in ('systemd', 'xdg', 'runit'):
            with self.subTest(kind=kind):
                self.cli('install', '--autostart', kind)
                receipt = json.loads((self.prefix / life.RECEIPT).read_text())
                expected = {'systemd': 'systemd/user/ryoni.service', 'xdg': 'autostart/ryoni.desktop', 'runit': 'service/ryoni/run'}[kind]
                path = Path(self.env['XDG_CONFIG_HOME']) / expected
                self.assertIn(str(path), receipt['files'])
                self.assertTrue(path.exists())
                if kind == 'systemd':
                    self.assertIn('ExecStart="' + str(self.prefix), path.read_text())
                self.cli('uninstall')
                self.assertFalse(path.exists())

    def test_install_and_rollback_across_filesystems(self):
        shared = Path('/dev/shm')
        if not shared.is_dir() or shared.stat().st_dev == self.root.stat().st_dev:
            self.skipTest('/dev/shm is not a separate filesystem')
        with tempfile.TemporaryDirectory(prefix='ryoni-test-', dir=shared) as temporary:
            data = Path(temporary) / 'relocated data'
            with mock.patch.dict(os.environ, {'XDG_DATA_HOME': str(data)}):
                self.cli('install')
                icon = data / 'icons/hicolor/scalable/apps/ryoni.svg'
                self.assertEqual(icon.read_text(), '<svg/>')
                life.PREFIX = self.prefix
                original = icon.read_bytes()
                tx = life.Transaction(self.prefix)
                tx.put(icon, source=self.payload / 'share/ryoni/desktop/shell.qml')
                life.recover(self.prefix)
                self.assertEqual(icon.read_bytes(), original)
                self.cli('uninstall')
                self.assertFalse(icon.exists())

    def test_default_to_relocated_xdg_contexts_are_all_stopped_retired_and_purged(self):
        variables = ('XDG_CONFIG_HOME', 'XDG_DATA_HOME', 'XDG_STATE_HOME', 'XDG_RUNTIME_DIR')
        with mock.patch.dict(os.environ, {}, clear=False):
            for name in variables:
                os.environ.pop(name, None)
            self.cli('install', '--harness', 'all')
            old_kura = self.home / '.local/share/ryoku/oni/kura/kura.db'
            old_shell = self.home / '.config/ryoku/shell.json'
            self.put(old_kura, 'old sealed state')
            self.put(old_shell, '{\"oni\":{\"on\":false},\"keep\":1}')
            old_runtime = Path(self.env['TMPDIR']) / f'onid-{os.getuid()}'
            self.put(old_runtime / 'owned-marker', 'old runtime')
        self.cli('install', '--harness', 'all')
        unrelated = self.home / 'keep my project'
        self.put(unrelated, 'authored source')
        with mock.patch.object(life, 'run', wraps=life.run) as called, mock.patch.object(life, 'clear_keyring'):
            life.uninstall(argparse.Namespace(purge=True, yes=True, tools=str(self.payload / 'bin'), checkout=None, legacy=False, legacy_rashin=False))
        self.assertFalse(old_kura.exists())
        self.assertFalse(self.marker.exists())
        self.assertFalse(old_runtime.exists())
        self.assertEqual(json.loads(old_shell.read_text()), {'keep': 1})
        self.assertEqual(unrelated.read_text(), 'authored source')
        stop_contexts = [c.kwargs['location'] for c in called.call_args_list if len(c.args[0]) > 1 and c.args[0][1] == 'stop']
        self.assertTrue(any('XDG_RUNTIME_DIR' not in ctx for ctx in stop_contexts))
        self.assertTrue(any(ctx.get('XDG_RUNTIME_DIR') == self.env['XDG_RUNTIME_DIR'] for ctx in stop_contexts))

    def test_worktree_in_either_context_protects_all_kura_before_keyring_clear(self):
        old = {'XDG_DATA_HOME': str(self.home / 'old data'), 'TMPDIR': self.env['TMPDIR']}
        old_kura = Path(old['XDG_DATA_HOME']) / 'ryoku/oni/kura/kura.db'
        self.put(old_kura, 'old sealed state')
        worktree = self.marker.parent.parent / 'chats/authored/.git'
        self.put(worktree, 'gitdir: /external/repo')
        with mock.patch.object(life, 'run') as called:
            with self.assertRaisesRegex(RuntimeError, 'authored git worktrees'):
                life.purge_data([old, dict(os.environ)])
            called.assert_not_called()
        self.assertTrue(old_kura.exists())
        self.assertTrue(self.marker.exists())

    def test_no_xdg_runtime_broker_preflight_uses_isolated_tmpdir(self):
        with mock.patch.dict(os.environ, {}, clear=False):
            os.environ.pop('XDG_RUNTIME_DIR', None)
            path = Path(self.env['TMPDIR']) / f'onid-{os.getuid()}/start.sock'
            path.parent.mkdir()
            with socket.socket(socket.AF_UNIX, socket.SOCK_STREAM) as broker:
                broker.bind(str(path))
                broker.listen()
                self.cli('install', ok=False)
                self.assertFalse(self.prefix.exists())
                self.assertTrue(path.exists())

    def test_purge_keyring_clear_is_exactly_application_scoped_and_once(self):
        exists = Path.exists
        with mock.patch.dict(os.environ, {'DBUS_SESSION_BUS_ADDRESS': 'test-only'}):
            with mock.patch.object(Path, 'exists', lambda p: p == Path('/usr/bin/secret-tool') or exists(p)):
                with mock.patch.object(life, 'run', return_value=subprocess.CompletedProcess([], 0, '', '')) as called:
                    life.purge_data([dict(os.environ), {'TMPDIR': self.env['TMPDIR']}])
        called.assert_called_once_with([Path('/usr/bin/secret-tool'), 'clear', 'service', 'dev.ryoku.oni'], check=False, capture=True)
        self.assertFalse(self.marker.exists())

    def test_switching_autostart_removes_obsolete_owned_payload(self):
        self.cli('install', '--autostart', 'runit')
        run = Path(self.env['XDG_CONFIG_HOME']) / 'service/ryoni/run'
        self.assertTrue(run.exists())
        self.cli('install', '--autostart', 'xdg')
        self.assertFalse(run.exists())

    def test_mode_change_is_a_preserved_user_modification(self):
        self.cli('install')
        asset = self.prefix / 'share/ryoni/desktop/shell.qml'
        asset.chmod(0o600)
        self.cli('uninstall', ok=False)
        self.assertTrue(asset.exists())
        self.assertEqual(asset.stat().st_mode & 0o777, 0o600)

    def test_purge_without_keyring_preserves_state_and_cleanup_tools(self):
        self.cli('install')
        result = self.cli('uninstall', '--purge', '--yes', fake_keyring=False, ok=False)
        self.assertIn('session keyring unavailable', result.stderr)
        self.assertTrue(self.marker.exists())
        self.assertTrue((self.prefix / 'bin/onid').exists())
        self.assertTrue((self.prefix / 'bin/ryoni-uninstall').exists())
        self.assertIn('oni', json.loads(self.shell.read_text()))

    def test_keyring_failure_happens_before_any_state_erasure(self):
        exists = Path.exists
        with mock.patch.dict(os.environ, {'DBUS_SESSION_BUS_ADDRESS': 'test-only'}):
            with mock.patch.object(Path, 'exists', lambda p: p == Path('/usr/bin/secret-tool') or exists(p)):
                with mock.patch.object(life, 'run', return_value=subprocess.CompletedProcess([], 2, '', 'locked')):
                    with self.assertRaisesRegex(RuntimeError, 'state was preserved'):
                        life.purge_data()
        self.assertTrue(self.marker.exists())
        self.assertIn('oni', json.loads(self.shell.read_text()))

    def test_owned_native_host_stops_but_open_app_is_never_killed(self):
        bindir = self.prefix / 'bin'
        bindir.mkdir(parents=True)
        for name in ('ryoni-service', 'ryoni-app'):
            shutil.copyfile('/usr/bin/sleep', bindir / name)
            (bindir / name).chmod(0o755)
        host = subprocess.Popen([str(bindir / 'ryoni-service'), '30'])
        app = subprocess.Popen([str(bindir / 'ryoni-app'), '30'])
        def cleanup(process):
            if process.poll() is None:
                process.terminate()
            process.wait(timeout=2)
        self.addCleanup(cleanup, host)
        self.addCleanup(cleanup, app)
        receipt = {'files': {str(bindir / 'ryoni-service'): life.digest(bindir / 'ryoni-service')}}
        with self.assertRaisesRegex(RuntimeError, 'close the Ryoni app'):
            with life.owned_processes(receipt):
                self.fail('open app was not detected')
        self.assertIsNone(app.poll())
        self.assertIsNone(host.poll())
        app.terminate()
        app.wait(timeout=2)
        with life.owned_processes(receipt) as processes:
            life.stop_owned_processes(processes)
        self.assertEqual(host.wait(timeout=2), -15)

    def test_explicit_legacy_cleanup_allows_fresh_install_and_preserves_unrelated(self):
        for name in life.BINARIES:
            self.put(self.prefix / 'bin' / name, 'old user deployed Ryoni binary\\n', 0o755)
        self.put(self.prefix / 'bin' / 'unrelated', 'keep this program')
        marker = Path(self.env['XDG_STATE_HOME']) / 'ryoku/first-login/ryoni'
        sibling = marker.parent / 'another-app'
        self.put(marker, '')
        self.put(sibling, 'keep this installer flag')
        self.cli('uninstall', '--legacy', ok=False)
        self.assertTrue((self.prefix / 'bin/onid').exists())
        self.cli('uninstall', '--legacy', '--yes')
        for name in life.BINARIES:
            self.assertFalse((self.prefix / 'bin' / name).exists())
        self.assertFalse(marker.exists())
        self.assertTrue(sibling.exists())
        self.assertTrue(self.marker.exists())
        self.assertEqual((self.prefix / 'bin/unrelated').read_text(), 'keep this program')
        self.cli('install')
        self.assertTrue((self.prefix / 'bin/onid').exists())

    def test_legacy_symlink_is_reported_without_following_or_removing_it(self):
        target = self.root / 'unrelated executable'
        self.put(target, 'mine')
        alias = self.prefix / 'bin/ryoni'
        alias.parent.mkdir(parents=True)
        alias.symlink_to(target)
        self.cli('uninstall', '--legacy', '--yes', ok=False)
        self.assertTrue(alias.is_symlink())
        self.assertEqual(target.read_text(), 'mine')

    def test_purge_removes_only_unchanged_legacy_first_login_flag(self):
        self.cli('install')
        marker = Path(self.env['XDG_STATE_HOME']) / 'ryoku/first-login/ryoni'
        sibling = marker.parent / 'keep'
        self.put(marker, '')
        self.put(sibling, 'other application')
        self.cli('uninstall', '--purge', '--yes')
        self.assertFalse(marker.exists())
        self.assertEqual(sibling.read_text(), 'other application')

    def test_legacy_cleanup_never_kills_unreceipted_named_process(self):
        executable = self.prefix / 'bin/onid'
        executable.parent.mkdir(parents=True)
        shutil.copyfile('/usr/bin/sleep', executable)
        executable.chmod(0o755)
        process = subprocess.Popen([str(executable), '30'])
        try:
            result = self.cli('uninstall', '--legacy', '--yes', ok=False)
            self.assertIn('running unowned/modified binary', result.stderr)
            self.assertIsNone(process.poll())
            self.assertTrue(executable.exists())
        finally:
            process.terminate()
            process.wait(timeout=2)

    def test_rashin_alias_requires_explicit_named_legacy_opt_in(self):
        alias = self.prefix / 'bin/rashin'
        self.put(alias, 'old application', 0o755)
        self.cli('uninstall', '--legacy', '--yes')
        self.assertTrue(alias.exists())
        self.cli('uninstall', '--legacy', '--legacy-rashin', '--yes')
        self.assertFalse(alias.exists())

    def test_runit_generated_state_is_retired_without_touching_other_services(self):
        self.cli('install', '--autostart', 'runit')
        root = Path(self.env['XDG_CONFIG_HOME']) / 'service'
        supervise = root / 'ryoni/supervise'
        supervise.mkdir()
        self.put(supervise / 'lock', '')
        self.put(supervise / 'status', '0' * 20)
        self.put(supervise / 'pid', '1234\n')
        self.put(supervise / 'stat', 'down\n')
        os.mkfifo(supervise / 'control')
        os.mkfifo(supervise / 'ok')
        self.put(root / 'other/run', 'keep my service')
        self.cli('uninstall')
        self.assertFalse((root / 'ryoni').exists())
        self.assertTrue((root / 'other/run').exists())

    def test_modified_launch_files_refuse_uninstall_before_any_asset_removal(self):
        for kind in ('systemd', 'runit'):
            with self.subTest(kind=kind):
                self.cli('install', '--autostart', kind)
                path = Path(self.env['XDG_CONFIG_HOME']) / ('systemd/user/ryoni.service' if kind == 'systemd' else 'service/ryoni/run')
                if kind == 'runit':
                    (path.parent / 'supervise').mkdir()
                before = path.read_bytes()
                path.write_text('[Service]\nExecStart=/usr/bin/sleep 30\n' if kind == 'systemd' else '#!/bin/sh\nexec /usr/bin/sleep 30\n')
                self.cli('uninstall', ok=False)
                self.assertTrue((self.prefix / 'bin/ryoni-app').exists())
                self.assertIn('/usr/bin/sleep', path.read_text())
                path.write_bytes(before)
                self.cli('uninstall')

    def test_foreign_loaded_systemd_unit_is_never_stopped(self):
        self.cli('install', '--autostart', 'systemd')
        receipt = json.loads((self.prefix / life.RECEIPT).read_text())
        unit = Path(self.env['XDG_CONFIG_HOME']) / 'systemd/user/ryoni.service'
        foreign = subprocess.Popen(['/usr/bin/sleep', '30'])
        try:
            for variant in ('fragment', 'exec', 'dropin', 'pid'):
                with self.subTest(variant=variant):
                    props = {'FragmentPath': str(unit), 'LoadState': 'loaded',
                             'ExecStart': '{ path=' + str(self.prefix / 'bin/ryoni-service') + ' ; argv[]=ryoni-service daemon ; }',
                             'MainPID': str(foreign.pid), 'DropInPaths': ''}
                    if variant == 'fragment':
                        props['FragmentPath'] = str(self.root / 'foreign.service')
                    elif variant == 'exec':
                        props['ExecStart'] = '{ path=/usr/bin/sleep ; argv[]=/usr/bin/sleep 30 ; }'
                    elif variant == 'dropin':
                        props['DropInPaths'] = str(self.root / 'override.conf')
                    def respond(argv, **_kwargs):
                        if argv[:3] == ['systemctl', '--user', 'show-environment']:
                            return subprocess.CompletedProcess(argv, 0, '', '')
                        if argv[:3] == ['systemctl', '--user', 'show']:
                            return subprocess.CompletedProcess(argv, 0, '\n'.join(k + '=' + v for k, v in props.items()), '')
                        self.fail('foreign manager/runtime stop was attempted: ' + str(argv))
                    with mock.patch.object(life, 'run', side_effect=respond):
                        with self.assertRaises(RuntimeError):
                            life.service_stop(receipt)
                    self.assertIsNone(foreign.poll())
        finally:
            foreign.terminate()
            foreign.wait(timeout=2)

    def test_missing_library_on_stderr_is_reported_before_installing(self):
        self.tool('ldd', '#!/bin/sh\necho "GLIBC_9.99 not found" >&2\nexit 1\n')
        result = self.cli('install', ok=False)
        self.assertIn('missing shared libraries', result.stderr)
        self.assertFalse((self.prefix / 'bin/onid').exists())

    def test_wizard_accepts_comma_separated_harness_ids_with_spaces(self):
        with mock.patch('sys.stdin.isatty', return_value=True), mock.patch('builtins.input', return_value='claude, codex'):
            selected = life.select_harnesses(self.payload / 'bin/onid', [], False)
        self.assertEqual(selected, ['claude', 'codex'])

    def hold_undumpable_app_lock(self, path):
        helper = r'''
import ctypes, fcntl, os, pathlib, sys
libc = ctypes.CDLL(None, use_errno=True)
if libc.prctl(4, 0, 0, 0, 0) != 0:
    raise OSError(ctypes.get_errno(), "PR_SET_DUMPABLE")
path = pathlib.Path(sys.argv[1])
path.parent.mkdir(mode=0o700, parents=True, exist_ok=True)
fd = os.open(path, os.O_CREAT | os.O_RDWR | os.O_CLOEXEC | os.O_NOFOLLOW, 0o600)
fcntl.flock(fd, fcntl.LOCK_EX | fcntl.LOCK_NB)
print("locked", flush=True)
sys.stdin.buffer.read(1)
'''
        process = subprocess.Popen([sys.executable, '-c', helper, str(path)],
                                   stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.PIPE)
        def cleanup():
            process.stdin.close()
            try:
                process.wait(timeout=2)
            finally:
                if process.poll() is None:
                    process.kill()
                    process.wait(timeout=2)
                process.stdout.close()
                process.stderr.close()
        self.addCleanup(cleanup)
        self.assertEqual(process.stdout.readline(), b'locked\n')
        return process

    def test_undumpable_app_lock_blocks_install_and_purge_before_asset_changes(self):
        self.cli('install')
        app = self.prefix / 'bin/ryoni-app'
        before = app.read_bytes()
        path = Path(self.env['XDG_RUNTIME_DIR']) / 'ryoni-app/app.lock'
        process = self.hold_undumpable_app_lock(path)
        for action, flags in (('install', ()), ('uninstall', ('--purge', '--yes'))):
            with self.subTest(action=action):
                result = self.cli(action, *flags, ok=False)
                self.assertIn('close the Ryoni app window', result.stderr)
                self.assertEqual(app.read_bytes(), before)
                self.assertEqual(self.marker.read_text(), 'sealed user data')
                self.assertIsNone(process.poll())

    def test_undumpable_app_in_saved_runtime_blocks_relocated_uninstall(self):
        self.cli('install')
        old = Path(self.env['XDG_RUNTIME_DIR']) / 'ryoni-app/app.lock'
        process = self.hold_undumpable_app_lock(old)
        runtime = self.home / 'new runtime'
        runtime.mkdir(mode=0o700)
        result = self.cli('uninstall', '--purge', '--yes', extra={'XDG_RUNTIME_DIR': str(runtime)}, ok=False)
        self.assertIn(str(old), result.stderr)
        self.assertTrue((self.prefix / 'bin/ryoni-app').exists())
        self.assertTrue(self.marker.exists())
        self.assertIsNone(process.poll())

    def test_undumpable_legacy_app_lock_uses_private_tmpdir_without_xdg_runtime(self):
        self.cli('install')
        with mock.patch.dict(os.environ, {}, clear=False):
            os.environ.pop('XDG_RUNTIME_DIR', None)
            path = Path(self.env['TMPDIR']) / f'ryoni-{os.getuid()}/app.lock'
            process = self.hold_undumpable_app_lock(path)
            result = self.cli('uninstall', '--purge', '--yes', ok=False)
        self.assertIn(str(path), result.stderr)
        self.assertTrue((self.prefix / 'bin/ryoni-app').exists())
        self.assertTrue(self.marker.exists())
        self.assertIsNone(process.poll())

    def test_undumpable_historical_xdg_instance_lock_blocks_cleanup(self):
        self.cli('install')
        path = Path(self.env['XDG_RUNTIME_DIR']) / 'ryoni/app.lock'
        process = self.hold_undumpable_app_lock(path)
        result = self.cli('uninstall', '--purge', '--yes', ok=False)
        self.assertIn(str(path), result.stderr)
        self.assertTrue((self.prefix / 'bin/ryoni-app').exists())
        self.assertTrue(self.marker.exists())
        self.assertIsNone(process.poll())

    def test_unlocked_current_and_legacy_instance_files_do_not_block_cleanup(self):
        self.cli('install')
        for name in ('ryoni-app', 'ryoni'):
            self.put(Path(self.env['XDG_RUNTIME_DIR']) / name / 'app.lock', '', 0o600)
        self.cli('uninstall', '--purge', '--yes')
        for name in ('ryoni-app', 'ryoni'):
            self.assertFalse((Path(self.env['XDG_RUNTIME_DIR']) / name).exists())


if __name__ == '__main__':
    unittest.main(verbosity=2)
