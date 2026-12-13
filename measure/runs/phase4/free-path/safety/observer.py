# card: A46
"""Observe one trusted Linux CLI on a disposable project. No host proof.

Run with --binary <trusted release executable> --approved-digest <external SHA-256>
and --profile <shipped id>. Requires strace. The control opens a product marker
and creates a local socket pair. Only counts leave the temporary directory.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import tempfile


SOCKETS = 'socket,socketpair,connect,bind,accept,accept4,sendto,sendmsg,sendmmsg'
CALL = re.compile(r'^\d+\s+(' + SOCKETS.replace(',', '|') + r')\(')
MARKER = 'synthetic-product-marker'
CONTROL = b'import socket; a,b=socket.socketpair(); a.close(); b.close(); open("synthetic-product-marker").close()'
PATH_SAMPLE = b'{"steps":[{"action":"write-test","read":["test-code"]}]}'


def require(condition, reason):
    if not condition:
        raise SystemExit(reason)


def run(argv, folder, env, data=b'', code=0):
    result = subprocess.run(argv, cwd=folder, env=env, input=data, capture_output=True, timeout=30)
    require(result.returncode == code, 'unexpected command exit or observer unavailable')
    return result.stdout


def check_upgrade(project, binary, env):
    """Only alter the synthetic revision. Approve exactly the intended one-file change."""
    package = binary.parents[2]
    revision = project.parent / 'revision'
    shutil.copytree(package, revision, symlinks=True)
    revised = revision / binary.relative_to(package)
    require(revised.read_bytes() == binary.read_bytes(), 'unexpected revision executable')
    with (revision / 'START.md').open('ab') as document:
        document.write(b'\nSynthetic revision\n')
    digest = run([revised, 'install', '--digest'], project.parent, env).decode('ascii').strip()
    require(digest != env['FACTORY_TRUST_SHA256'], 'revision not detected')
    run([revised, 'install', '--project', project, '--trust-sha256', digest], project.parent, env)
    return dict(env, FACTORY_TRUST_SHA256=digest)


def observe(options, folder):
    project = folder / 'copy'
    project.mkdir()
    (project / MARKER).write_text('synthetic', encoding='ascii')
    work = project / '.light-factory'
    env = dict(PATH=os.defpath, LANG='C')
    source = options.binary.resolve(strict=True)
    digest = options.approved_digest.lower()
    require(re.fullmatch('[a-f0-9]{64}', digest), 'expected an approved SHA-256 digest')
    run([source, 'install', '--project', project, '--trust-sha256', digest], folder, env)
    binary = work / 'factory' / 'bin' / source.parent.name / source.name
    require(source.read_bytes() == binary.read_bytes(), 'installed executable differs')
    env.update(FACTORY_TRUST_SHA256=digest, FACTORY_SAFE_COPY=str(project))
    print('case sockets product knowledge journal')

    def trace(label, argv, data=b'', code=0, settings=env):
        logfile = folder / (label + '.trace')
        command = ['strace', '-qq', '-f', '-yy', '-s', '4096', '-o', logfile,
                   '-e', 'trace=%file,' + SOCKETS, '--', *argv]
        output = run(command, project, settings, data, code)
        lines = logfile.read_text(encoding='utf-8', errors='replace').splitlines()
        require(any('execve(' in line for line in lines), 'incomplete trace')
        calls = [match[1] for line in lines if (match := CALL.match(line))]
        product, knowledge, journal = (
            sum(name in line for line in lines) for name in (MARKER, 'knowledge.yaml', 'journal.jsonl')
        )
        print(label, len(calls), product, knowledge, journal)
        if label == 'control':
            require('socketpair' in calls and product, 'control missing')
            return
        require(not calls and not product, 'unexpected socket or product access')
        if label == 'old-probe-after-upgrade':
            require(b'probe' in output, 'upgrade refusal unrelated to probe')
        if code or label in ('probe', 'reprobe'):
            require(not knowledge and not journal, 'opened local data before checks')
        if label in ('start', 'after-reprobe'):
            require(knowledge and journal, 'observer missed ordinary local access')

    trace('control', [sys.executable, '-I', '-B', '-S', '-'], data=CONTROL)
    start = [binary, 'context', '--free']
    probe = [binary, 'host_adapter', 'probe', '--profile', options.profile]
    trace('no-probe', start, code=1)
    trace('probe', probe)
    trace('wrong-digest', start, code=1, settings=dict(env, FACTORY_TRUST_SHA256='0' * 64))
    trace('wrong-copy', start, code=1, settings=dict(env, FACTORY_SAFE_COPY=str(folder)))
    trace('wrong-profile', start, code=1, settings=dict(env, FACTORY_HOST_PROFILE=options.profile + '-other'))
    trace('in-launch', start, code=1, settings=dict(env, FACTORY_KIND=''))
    receipt = work / 'host-probe.json'
    original = receipt.read_bytes()
    try:
        receipt.write_bytes(b'{"profile":"other",' + original.lstrip()[1:])
        trace('duplicate-profile', start, code=1)
        changed = json.loads(original)
        changed['sha256'] = '0' * 64
        receipt.write_text(json.dumps(changed), encoding='utf-8')
        trace('stale-probe', start, code=1)
    finally:
        receipt.write_bytes(original)
    require(receipt.read_bytes() == original, 'receipt reset failed')
    trace('start', start)
    trace('words', [binary, 'collect', 'words'], data=b'synthetic')
    trace('path', [binary, 'collect', 'path'], data=PATH_SAMPLE)
    revised = check_upgrade(project, binary, env)
    trace('old-probe-after-upgrade', start, code=1, settings=revised)
    trace('reprobe', probe, settings=revised)
    trace('after-reprobe', start, settings=revised)
    print('observed binary SHA-256', hashlib.sha256(binary.read_bytes()).hexdigest())


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--binary', type=Path, required=True)
    parser.add_argument('--approved-digest', required=True)
    parser.add_argument('--profile', required=True)
    with tempfile.TemporaryDirectory(prefix='free-observer-') as name:
        observe(parser.parse_args(), Path(name))
