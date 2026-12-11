"""Window smoke for formnet: the built binary serves the client, the page's
bearer token leaves the address bar and survives a reload, the Home screen
shows over an empty recording and goes away from its Flows item, the views
switch, Setup shows the proxy, and a request sent through the proxy appears
in the Flows table with its detail pane.

Run from the repo root after `make build`:
    python -m pytest web/tests/window -q
"""

from __future__ import annotations

import os
import secrets
import socket
import subprocess
import tempfile
import time
import json
import urllib.error
import urllib.request
from pathlib import Path

import pytest
from playwright.sync_api import Page, sync_playwright

ROOT = Path(__file__).resolve().parents[3]
BINARY = ROOT / ("bin/formnet.exe" if os.name == "nt" else "bin/formnet")
PROXY_VARS = {"HTTP_PROXY", "HTTPS_PROXY", "ALL_PROXY", "NO_PROXY", "FORMNET_UPSTREAM_PROXY"}


def free_port() -> int:
    with socket.socket() as s:
        s.bind(("127.0.0.1", 0))
        return int(s.getsockname()[1])


def wait_for(url: str, timeout: float = 15.0) -> None:
    deadline = time.time() + timeout
    last = "no attempt"
    while time.time() < deadline:
        try:
            with urllib.request.urlopen(url, timeout=1) as res:
                if res.status == 200:
                    return
                last = f"status {res.status}"
        except (urllib.error.URLError, ConnectionError, OSError) as err:
            last = str(err)
        time.sleep(0.2)
    raise RuntimeError(f"{url} did not come up: {last}")


def read_claim(proc: subprocess.Popen) -> str:
    """The window's claim code, from the address `formnet serve` logs (#claim=...)."""
    deadline = time.time() + 10
    while time.time() < deadline:
        line = proc.stderr.readline()
        if "#claim=" in line:
            return line.split("#claim=", 1)[1].split()[0].strip('"')
    raise RuntimeError("formnet serve logged no claim code")


@pytest.fixture(scope="module")
def server():
    if not BINARY.exists():
        pytest.skip(f"{BINARY} is missing; run `make build` first")
    port, proxy_port = free_port(), free_port()
    token = secrets.token_hex(16)
    with tempfile.TemporaryDirectory(prefix="formnet-window-") as data:
        env = {
            **{k: v for k, v in os.environ.items() if k.upper() not in PROXY_VARS},
            "FORMNET_DATA": data,
            "FORMNET_ADDR": f"127.0.0.1:{port}",
            "FORMNET_PROXY_ADDR": f"127.0.0.1:{proxy_port}",
            "FORMNET_TOKEN": token,
        }
        proc = subprocess.Popen(
            [str(BINARY), "serve"],
            env=env,
            stdout=subprocess.PIPE,
            stderr=subprocess.PIPE,
            text=True,
        )
        urllib.request.install_opener(urllib.request.build_opener(urllib.request.ProxyHandler({})))
        try:
            try:
                wait_for(f"http://127.0.0.1:{port}/healthz")
            except RuntimeError as err:
                if proc.poll() is not None:
                    _, stderr = proc.communicate(timeout=2)
                    raise RuntimeError(f"formNET exited with {proc.returncode}: {stderr}") from err
                raise
            yield {"url": f"http://127.0.0.1:{port}", "proxy": f"http://127.0.0.1:{proxy_port}", "token": token, "data": data, "claim": read_claim(proc)}
        finally:
            urllib.request.install_opener(None)
            proc.terminate()
            try:
                proc.wait(timeout=5)
            except subprocess.TimeoutExpired:
                proc.kill()


@pytest.fixture(scope="module")
def page(server):
    with sync_playwright() as pw:
        browser = pw.chromium.launch()
        context = browser.new_context(viewport={"width": 1400, "height": 900})
        pg = context.new_page()
        errors: list[str] = []
        pg.on("console", lambda msg: errors.append(msg.text) if msg.type == "error" else None)
        pg.on("pageerror", lambda err: errors.append(str(err)))
        # The page is opened once with the token in the address and the claim
        # code in its fragment, as formnet serve prints it; the client keeps the
        # token (module and sessionStorage), claims the window key with the code
        # and removes both from the address.
        pg.goto(f"{server['url']}/?token={server['token']}#claim={server['claim']}")
        pg.wait_for_selector(".cv-titlebar")
        pg.wait_for_selector("body.app-ready")
        yield pg, errors
        browser.close()


def send_through_proxy(proxy: str, url: str) -> int:
    """GET url as an absolute-form request on a connection to the proxy itself.

    urllib's ProxyHandler skips a proxy given to it for any host NO_PROXY names
    (127.0.0.1 among them in most setups), which sent the request around FormNET.
    """
    import http.client

    conn = http.client.HTTPConnection(proxy.removeprefix("http://"), timeout=5)
    try:
        conn.request("GET", url)
        res = conn.getresponse()
        res.read()
        return int(res.status)
    finally:
        conn.close()


@pytest.fixture(scope="session")
def target():
    """A throwaway local HTTP server to send through the proxy.

    formNET refuses requests to its own addresses, so the smoke needs a
    different loopback listener as the destination.
    """
    import http.server
    import threading

    class Quiet(http.server.BaseHTTPRequestHandler):
        def do_GET(self):  # noqa: N802 (stdlib name)
            body = b'{"hello":"formnet"}'
            self.send_response(200)
            self.send_header("Content-Type", "application/json")
            self.send_header("Content-Length", str(len(body)))
            self.end_headers()
            self.wfile.write(body)

        def log_message(self, *args):  # silence
            return

    httpd = http.server.HTTPServer(("127.0.0.1", 0), Quiet)
    thread = threading.Thread(target=httpd.serve_forever, daemon=True)
    thread.start()
    try:
        yield f"http://127.0.0.1:{httpd.server_address[1]}"
    finally:
        httpd.shutdown()


def test_token_leaves_address_and_api_needs_it(page: tuple[Page, list[str]], server) -> None:
    pg, _ = page
    # The client moved the token out of the address bar (history.replaceState).
    assert pg.url == server["url"] + "/", f"address is {pg.url}, not /"
    assert pg.locator(".session-lost").count() == 0
    # A request without the Authorization header (plain urllib) gets 401 JSON.
    try:
        urllib.request.urlopen(server["url"] + "/api/status", timeout=5)
        raise AssertionError("/api/status without a token answered 200")
    except urllib.error.HTTPError as err:
        assert err.code == 401, f"/api/status without a token answered {err.code}"
        assert "error" in json.loads(err.read().decode())
    # With the bearer header it answers.
    req = urllib.request.Request(server["url"] + "/api/status", headers={"Authorization": f"Bearer {server['token']}"})
    with urllib.request.urlopen(req, timeout=5) as res:
        assert res.status == 200


def test_reload_keeps_the_session(page: tuple[Page, list[str]], server) -> None:
    pg, errors = page
    # The token survives a reload through sessionStorage; the address stays /.
    pg.reload()
    pg.wait_for_selector(".cv-titlebar", timeout=10000)
    pg.wait_for_selector("body.app-ready", timeout=10000)
    assert pg.url == server["url"] + "/"
    assert pg.locator(".session-lost").count() == 0
    # The status bar names the server once the stream is up.
    pg.wait_for_selector(".cv-st-engine:has-text('Server')", timeout=10000)
    assert errors == [], f"console errors after reload: {errors}"


def test_home_shows_over_an_empty_recording(page: tuple[Page, list[str]]) -> None:
    pg, _ = page
    # No flows yet: the Home screen covers the views; its Flows item puts it away.
    home = pg.locator(".cv-home")
    home.wait_for(state="visible", timeout=10000)
    assert home.locator(".cv-home-brand").inner_text().startswith("FormNET")
    home.locator(".cv-home-nav [data-cmd='view-flows']").click()
    home.wait_for(state="hidden", timeout=5000)
    assert pg.locator(".view-flows").is_visible()
    # The brand mark brings it back; Escape leaves it.
    pg.locator(".cv-brand").click()
    home.wait_for(state="visible", timeout=5000)
    pg.keyboard.press("Escape")
    home.wait_for(state="hidden", timeout=5000)


def test_title_and_views(page: tuple[Page, list[str]]) -> None:
    pg, _ = page
    assert pg.title() == "FormNET"
    for name in ("Hosts", "Machine", "Setup", "Flows"):
        pg.locator(".cv-tab-strip").get_by_role("tab", name=name, exact=True).click()
        panel = pg.locator(f".view-{name.lower()}")
        assert panel.is_visible(), f"{name} view did not show"


def test_setup_shows_proxy_address(page: tuple[Page, list[str]], server) -> None:
    pg, _ = page
    pg.locator(".cv-tab-strip").get_by_role("tab", name="Setup", exact=True).click()
    addr = server["proxy"].removeprefix("http://")
    pg.wait_for_selector(f".view-setup code.cv-setup-addr:has-text('{addr}')", timeout=10000)
    assert pg.locator(".view-setup").get_by_text("Root certificate").is_visible()


def test_proxied_request_appears_with_detail(page: tuple[Page, list[str]], server, target) -> None:
    pg, errors = page
    pg.locator(".cv-tab-strip").get_by_role("tab", name="Flows", exact=True).click()
    status = send_through_proxy(server["proxy"], target + "/hello")
    assert status == 200
    row = pg.locator("table.flows tbody tr", has_text="127.0.0.1").first
    row.wait_for(timeout=5000)
    assert "/hello" in row.inner_text()
    row.click()
    pane = pg.locator("aside.detail")
    pane.wait_for(state="visible", timeout=5000)
    pane.get_by_role("tab", name="Request", exact=True).click()
    pg.wait_for_selector("aside.detail dl.headers dt", timeout=5000)
    assert pane.locator("dl.headers dt").count() >= 1
    pg.keyboard.press("Escape")
    pane.wait_for(state="hidden", timeout=2000)
    assert errors == [], f"console errors: {errors}"


def ask_window(server, body: dict, out: dict) -> None:
    """POST /api/proxy with the outside agents' key, as formnet mcp does; FormNET holds it until the window answers."""
    with open(os.path.join(server["data"], "agent-token"), encoding="utf-8") as f:
        agent_key = f.read().strip()
    req = urllib.request.Request(
        server["url"] + "/api/proxy",
        data=json.dumps(body).encode(),
        method="POST",
        headers={"Authorization": f"Bearer {agent_key}", "Content-Type": "application/json"},
    )
    try:
        with urllib.request.urlopen(req, timeout=30) as res:
            out.update({"outcome": "approved", "status": res.status})
    except urllib.error.HTTPError as err:
        said = json.loads(err.read() or b"{}").get("error", "")
        out.update({"outcome": "declined" if "declined" in said else said, "status": err.code})


@pytest.mark.parametrize("button,outcome", [("Deny", "declined"), ("Allow once", "approved")])
def test_agent_request_asks_in_the_window(page: tuple[Page, list[str]], server, button: str, outcome: str) -> None:
    import threading

    pg, errors = page
    answer: dict = {}
    asker = threading.Thread(target=ask_window, args=(server, {"intercept": "off"}, answer))
    asker.start()
    dlg = pg.locator(".fn-approval-dlg")
    dlg.wait_for(state="visible", timeout=10000)
    assert "An outside agent (formnet mcp) asks to change HTTPS interception" in dlg.inner_text()
    assert dlg.get_by_role("button", name="Always for this tool", exact=True).count() == 1
    assert dlg.locator("dd").first.inner_text() == "off"
    # Deny has the focus, so Return alone never allows.
    assert pg.evaluate("document.activeElement.textContent") == "Deny"
    dlg.get_by_role("button", name=button, exact=True).click()
    asker.join(timeout=10)
    assert answer.get("outcome") == outcome
    dlg.wait_for(state="hidden", timeout=2000)
    assert errors == [], f"console errors: {errors}"
