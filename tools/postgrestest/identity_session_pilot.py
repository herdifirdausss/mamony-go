"""Run the existing Identity browser session test against a disposable local fixture."""

import json
import os
from pathlib import Path
import platform
import re
import shutil
import signal
import subprocess
import tempfile
import time
import uuid


BROWSER_DIR = "./internal/modules/identity/internal/integration/browser"
BROWSER_PACKAGE = "github.com/herdifirdausss/mamony-go" + BROWSER_DIR[1:]
SESSION_TEST = "TestIdentityZBrowserSessionE2E"
STOP_SIGNALS = (signal.SIGINT, signal.SIGTERM, signal.SIGHUP)
PLAYWRIGHT_PREFLIGHT = """
const installed = require('./tools/browsercheck/node_modules/playwright/package.json');
const planned = require('./tools/browsercheck/package.json').dependencies.playwright;
if (installed.version !== planned) process.exit(1);

const { chromium } = require('./tools/browsercheck/node_modules/playwright');
(async () => {
  const browser = await chromium.launch({headless: true});
  console.log('Node ' + process.version + ', Playwright ' + installed.version +
              ', Chromium ' + browser.version());
  await browser.close();
})().catch(() => { process.exitCode = 1; });
"""


class PilotError(Exception):
    """A runner failure whose message is suitable for the evidence summary."""


def stop(process):
    # Give the Playwright driver time to handle SIGTERM and close its browser.
    deadline = time.monotonic() + 4
    try:
        os.killpg(process.pid, signal.SIGTERM)
        while time.monotonic() < deadline:
            process.poll()
            os.killpg(process.pid, 0)
            time.sleep(0.1)
        os.killpg(process.pid, signal.SIGKILL)
    except ProcessLookupError:
        pass
    process.wait()


def run(args, env, timeout):
    # Keep raw subprocess output private. Test diagnostics can contain fixture data.
    with tempfile.TemporaryFile() as output, subprocess.Popen(
        args, env=env, stdin=subprocess.DEVNULL, stdout=output,
        stderr=subprocess.STDOUT, start_new_session=True,
    ) as process:
        try:
            process.wait(timeout=timeout)
        except (subprocess.TimeoutExpired, KeyboardInterrupt):
            stop(process)
            raise
        output.seek(0)
        return subprocess.CompletedProcess(
            args, process.returncode, output.read().decode("utf-8", errors="replace")
        )


def checked(args, env, timeout, message):
    try:
        result = run(args, env, timeout)
    except (OSError, subprocess.TimeoutExpired):
        raise PilotError(message) from None
    if result.returncode != 0:
        raise PilotError(message)
    return result.stdout.strip()


def local_docker_endpoint(env):
    context = os.environ.get("DOCKER_CONTEXT")
    endpoint = os.environ.get("DOCKER_HOST") if not context else None
    if endpoint is None:
        if not context:
            context = checked(["docker", "context", "show"], env, 5, "cannot identify Docker context")
        endpoint = checked(
            ["docker", "context", "inspect", "--format", "{{.Endpoints.docker.Host}}", "--", context],
            env, 5, "cannot inspect Docker context",
        )
    if not endpoint.startswith("unix:///") or not Path(endpoint[7:]).is_socket():
        raise PilotError("Docker must use an available local Unix socket")
    return endpoint


def preflight():
    if (platform.system(), platform.machine()) != ("Darwin", "arm64"):
        raise PilotError("the pilot target is macOS ARM64")
    env = {
        key: os.environ[key] for key in ("HOME", "PATH", "TMPDIR", "PLAYWRIGHT_BROWSERS_PATH")
        if key in os.environ
    }
    env.update(LC_ALL="C", GOENV="off", GOWORK="off")
    for command in ("docker", "git", "go", "make", "node", "psql"):
        if not shutil.which(command, path=env.get("PATH")):
            raise PilotError(f"missing prerequisite: {command}")

    # Pin every Docker invocation to the inspected socket. Do not pass a caller's
    # Docker flags or any database, Go test, or Node override to the fixture.
    env["DOCKER_HOST"] = local_docker_endpoint(env)
    checked(["docker", "info", "--format", "{{.ServerVersion}}"], env, 15, "Docker is unavailable")
    platform_image = checked(
        ["docker", "image", "inspect", "--format", "{{.Os}}/{{.Architecture}}", "postgres:18.7"],
        env, 10, "install the local postgres:18.7 image",
    )
    if platform_image != "linux/arm64":
        raise PilotError("the local postgres:18.7 image must be linux/arm64")

    expected_go = "go" + Path(".go-version").read_text().strip()
    env["GOTOOLCHAIN"] = expected_go
    goversion = checked(["go", "env", "GOVERSION"], env, 40, "the pinned Go toolchain is unavailable")
    if goversion != expected_go:
        raise PilotError("Go toolchain does not match .go-version")
    browser = checked(
        ["node", "-e", PLAYWRIGHT_PREFLIGHT], env, 20,
        "install the pinned Playwright package and Chromium headless shell",
    )
    commit = checked(["git", "rev-parse", "HEAD"], env, 5, "cannot identify checkout SHA")
    psql = checked(["psql", "--version"], env, 5, "cannot read psql version")
    print(f"Identity session pilot at {commit} on macOS {platform.mac_ver()[0]} ARM64", flush=True)
    print(f"{goversion}, {psql}, PostgreSQL 18.7, {browser}", flush=True)
    return env


def exact_session_pass(output):
    results = []
    for line in output.splitlines():
        try:
            event = json.loads(line)
        except ValueError:
            return False
        if not isinstance(event, dict):
            return False
        if event.get("Package") == BROWSER_PACKAGE and event.get("Test") == SESSION_TEST:
            if event.get("Action") in ("pass", "fail", "skip"):
                results.append(event["Action"])
    return results == ["pass"]


def verify_session(env, fixture):
    checked(
        ["sh", "-c", 'set -e; . tools/postgrestest/local-fixture.sh; start_local_fixture "$@"',
         "sh", "--name", fixture, "--pull=never"],
        env, 30, "cannot start the disposable PostgreSQL fixture",
    )
    binding = checked(
        ["docker", "port", fixture, "5432/tcp"], env, 10, "cannot read the fixture port",
    )
    match = re.fullmatch(r"127\.0\.0\.1:([1-9][0-9]{0,4})", binding)
    if not match or int(match[1]) > 65535:
        raise PilotError("the fixture must publish exactly one IPv4 loopback port")
    deadline = time.monotonic() + 30
    while True:
        remaining = deadline - time.monotonic()
        if remaining <= 0:
            raise PilotError("disposable PostgreSQL did not become ready")
        try:
            ready = run(
                ["docker", "exec", fixture, "pg_isready", "-U", "mamony_test_admin", "-d", "mamony_test_local"],
                env, min(remaining, 5),
            )
        except (OSError, subprocess.TimeoutExpired):
            raise PilotError("cannot check disposable PostgreSQL readiness") from None
        if ready.returncode == 0:
            break
        time.sleep(1)

    print(f"Fixture: {fixture} on loopback", flush=True)
    with_fixture = [
        "sh", "-c", 'set -e; . tools/postgrestest/local-fixture.sh; export_local_fixture_urls "$1"; shift; exec "$@"',
        "sh", match[1],
    ]
    postgres = checked(
        with_fixture + ["make", "integration"], env, 600, "PostgreSQL integration gate failed",
    )
    if "PostgreSQL integration gate: PASS" not in postgres.splitlines():
        raise PilotError("PostgreSQL integration gate returned without its PASS marker")
    print("PostgreSQL integration gate: PASS", flush=True)

    browser = checked(
        with_fixture + [
            "go", "test", "-json", "-tags=integration,browser_e2e", "-run", f"^{SESSION_TEST}$",
            "-count=1", "-timeout=6m", BROWSER_DIR,
        ],
        env, 380, "Chromium session test failed or timed out",
    )
    if not exact_session_pass(browser):
        raise PilotError(f"missing exact PASS for {SESSION_TEST}")
    print(f"{SESSION_TEST}: PASS (durable session and revocation assertions)", flush=True)


def verify_cleanup(env, fixture):
    # --rm may have removed it already. The resulting inventory decides cleanup.
    try:
        run(["docker", "rm", "-f", fixture], env, 15)
    except (OSError, subprocess.TimeoutExpired):
        pass
    names = checked(
        ["docker", "container", "ls", "-a", "--format", "{{.Names}}"],
        env, 10, f"cannot verify cleanup for fixture {fixture}",
    )
    if fixture in names.splitlines():
        raise PilotError(f"fixture {fixture} remains after cleanup")
    print(f"Fixture cleanup: PASS ({fixture})", flush=True)


def interrupt(_signum, _frame):
    for signum in STOP_SIGNALS:
        signal.signal(signum, signal.SIG_IGN)
    raise KeyboardInterrupt


def main():
    for signum in STOP_SIGNALS:
        signal.signal(signum, interrupt)
    try:
        env = preflight()
    except (OSError, PilotError) as error:
        message = str(error) if isinstance(error, PilotError) else "cannot read prerequisites"
        print(f"NOT RUN: {message}", flush=True)
        return 2
    except KeyboardInterrupt:
        print("NOT RUN: preflight interrupted", flush=True)
        return 2

    fixture = f"mamony-identity-session-{uuid.uuid4().hex}"
    started = time.monotonic()
    failure = None
    try:
        verify_session(env, fixture)
    except PilotError as error:
        failure = str(error)
    except KeyboardInterrupt:
        failure = "pilot interrupted"
    finally:
        for signum in STOP_SIGNALS:
            signal.signal(signum, signal.SIG_IGN)
        try:
            verify_cleanup(env, fixture)
        except PilotError as error:
            failure = f"{failure}; {error}" if failure else str(error)

    if failure:
        print(f"FAIL: {failure}", flush=True)
        return 1
    print(f"Identity session pilot: PASS ({time.monotonic() - started:.1f}s, including cleanup)", flush=True)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
