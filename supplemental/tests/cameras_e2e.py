#!/usr/bin/env python3
"""Exercise real, synthetic H.264 video through go2rtc and the built TNYlab UI.

Requires Python 3.10+, websocket-client, FFmpeg with libx264, go2rtc 1.11.0,
and a production hub binary containing the built frontend. Full UI coverage
also requires Python Playwright and system Google Chrome (H.264 support).

Environment:
  TNYLAB_HUB_BINARY    Absolute path to the production hub executable.
  GO2RTC_BINARY        Absolute path to go2rtc 1.11.0.
  CHROME_EXECUTABLE    Absolute path to system Google Chrome (full run).
  FFMPEG_BINARY        Optional, defaults to ffmpeg on PATH.
  CAMERA_E2E_ARTIFACTS  Optional output directory, defaults to build/camera-e2e.

Run: python supplemental/tests/cameras_e2e.py [--protocol-only]

All cameras are a generated test pattern. All listeners bind to 127.0.0.1.
No real DVR, network discovery, existing account, or user data is accessed.
The fixed ports 11984, 11985, 18091, and 18554 must be available.
"""

from __future__ import annotations

import argparse
import base64
import concurrent.futures
import json
import os
from pathlib import Path
import shutil
import struct
import subprocess
import tempfile
import time
import urllib.error
import urllib.request


HUB = "http://127.0.0.1:18091"
SOURCE = "http://127.0.0.1:11984"
RELAY = "http://127.0.0.1:11985"
RELAY_USER = "validation"
RELAY_PASSWORD = "local-test-only"
BASIC = "Basic " + base64.b64encode(f"{RELAY_USER}:{RELAY_PASSWORD}".encode()).decode()
CODECS = "avc1.640029,avc1.64002A,avc1.640033,avc1.4D4028,avc1.42E01E"
OPENER = urllib.request.build_opener(urllib.request.ProxyHandler({}))


def executable(variable: str, fallback: str | None = None) -> str:
    value = os.environ.get(variable) or (shutil.which(fallback) if fallback else None)
    if not value or not Path(value).is_file():
        raise RuntimeError(f"Set {variable} to an existing executable.")
    return str(Path(value).resolve())


def request(url: str, body=None, authorization: str | None = None):
    headers = {"Authorization": authorization} if authorization else {}
    data = None
    if body is not None:
        headers["Content-Type"] = "application/json"
        data = json.dumps(body).encode()
    with OPENER.open(urllib.request.Request(url, data=data, headers=headers), timeout=4) as response:
        raw = response.read()
        return json.loads(raw) if raw else None


def wait_until(predicate, description: str, timeout: float = 20):
    deadline = time.monotonic() + timeout
    while time.monotonic() < deadline:
        try:
            value = predicate()
            if value:
                return value
        except (OSError, urllib.error.URLError):
            pass
        time.sleep(0.1)
    raise AssertionError(f"Timed out waiting for {description}.")


def stream_counts() -> dict[str, int]:
    streams = request(RELAY + "/api/streams", authorization=BASIC)
    return {name: len((stream or {}).get("consumers") or []) for name, stream in streams.items()}


def wait_count(alias: str | None, count: int):
    def matched():
        counts = stream_counts()
        actual = sum(counts.values()) if alias is None else counts.get(alias, 0)
        return actual == count

    wait_until(matched, f"{alias or 'all streams'} consumer count {count}", timeout=10)


class Fixture:
    def __init__(self, directory: Path, artifacts: Path):
        self.directory = directory
        self.artifacts = artifacts
        self.processes: list[subprocess.Popen] = []
        self.logs = []
        self.ffmpeg = executable("FFMPEG_BINARY", "ffmpeg")

    def start(self, label: str, args: list[str], env=None):
        log = (self.artifacts / f"{label}.log").open("w", encoding="utf-8")
        self.logs.append(log)
        process = subprocess.Popen(args, cwd=self.directory, stdout=log, stderr=subprocess.STDOUT, env=env)
        self.processes.append(process)
        return process

    def ready(self, url: str, authorization: str | None = None):
        def available():
            if any(process.poll() is not None for process in self.processes):
                raise RuntimeError("A fixture process stopped unexpectedly; inspect the artifact logs.")
            return request(url, authorization=authorization)

        return wait_until(available, url + " readiness")

    def prepare(self):
        go2rtc = executable("GO2RTC_BINARY")
        hub = executable("TNYLAB_HUB_BINARY")
        (self.directory / "source.yaml").write_text(
            'api:\n  listen: "127.0.0.1:11984"\n'
            'rtsp:\n  listen: "127.0.0.1:18554"\n'
            'webrtc:\n  listen: ""\n  ice_servers: []\nstreams:\n  fixture:\n', encoding="utf-8"
        )
        aliases = [f"camera_{number}" for number in range(1, 5)] + ["camera_1_main"]
        (self.directory / "relay.yaml").write_text(
            'api:\n  listen: "127.0.0.1:11985"\n'
            f'  username: "{RELAY_USER}"\n  password: "{RELAY_PASSWORD}"\n  local_auth: true\n'
            'rtsp:\n  listen: ""\nwebrtc:\n  listen: ""\n  ice_servers: []\nstreams:\n'
            + "".join(f'  {alias}: "rtsp://127.0.0.1:18554/fixture"\n' for alias in aliases),
            encoding="utf-8",
        )
        cameras = [
            {"id": f"camera-{number}", "name": f"Test camera {number}", "location": "Generated test pattern",
             "stream": f"camera_{number}", "viewers": []}
            for number in range(1, 5)
        ]
        cameras[0]["main_stream"] = "camera_1_main"
        (self.directory / "cameras.json").write_text(
            json.dumps({"go2rtc_url": RELAY, "cameras": cameras}), encoding="utf-8"
        )
        self.start("source", [go2rtc, "-config", str(self.directory / "source.yaml")])
        self.ready(SOURCE + "/api")
        self.start("relay", [go2rtc, "-config", str(self.directory / "relay.yaml")])
        self.ready(RELAY + "/api", BASIC)
        self.start("ffmpeg", [
            self.ffmpeg, "-hide_banner", "-loglevel", "warning", "-re", "-f", "lavfi", "-i",
            "testsrc2=size=640x360:rate=10", "-c:v", "libx264", "-preset", "ultrafast", "-tune", "zerolatency",
            "-threads", "1", "-pix_fmt", "yuv420p", "-g", "10", "-an", "-f", "rtsp", "-rtsp_transport", "tcp",
            "rtsp://127.0.0.1:18554/fixture",
        ])
        wait_until(lambda: (request(SOURCE + "/api/streams").get("fixture") or {}).get("producers"), "generated RTSP publisher")
        environment = os.environ.copy()
        environment.update({
            "TNYLAB_CAMERAS_CONFIG": str(self.directory / "cameras.json"),
            "TNYLAB_GO2RTC_USERNAME": RELAY_USER, "TNYLAB_GO2RTC_PASSWORD": RELAY_PASSWORD,
            "APP_URL": HUB, "BESZEL_HUB_APP_URL": HUB,
            "AUTO_LOGIN": "", "BESZEL_HUB_AUTO_LOGIN": "",
            "TRUSTED_AUTH_HEADER": "", "BESZEL_HUB_TRUSTED_AUTH_HEADER": "",
            "CHECK_UPDATES": "false", "BESZEL_HUB_CHECK_UPDATES": "false", "ENV": "",
        })
        self.start("hub", [hub, "serve", "--http", "127.0.0.1:18091", "--dir", str(self.directory / "hub-data")], environment)
        self.ready(HUB + "/api/health")
        with urllib.request.urlopen(HUB + "/static/notices.txt", timeout=5) as response:
            assert response.headers.get("Cache-Control") == "no-cache", "Notices must revalidate after upgrades."
            notices = response.read().decode("utf-8")
            assert "===== vite@" in notices, "Bundled Vite runtime helpers need their license notice."
            assert "THIRD-PARTY-NOTICES.md" in notices, "Static asset notice index is missing."
        try:
            request(HUB + "/api/beszel/cameras")
        except urllib.error.HTTPError as error:
            assert error.code == 401, f"Anonymous catalog returned {error.code} instead of 401."
        else:
            raise AssertionError("Anonymous camera access succeeded.")
        identity = {"email": "camera-test@example.test", "password": "SyntheticCameraTest123!"}
        request(HUB + "/api/beszel/create-user", identity)
        auth = request(HUB + "/api/collections/users/auth-with-password", {"identity": identity["email"], "password": identity["password"]})
        catalog = request(HUB + "/api/beszel/cameras", authorization=auth["token"])
        assert catalog["enabled"] and len(catalog["cameras"]) == 4
        assert all("stream" not in camera and "viewers" not in camera for camera in catalog["cameras"])
        return auth

    def close(self):
        for process in reversed(self.processes):
            if process.poll() is None:
                process.terminate()
        for process in reversed(self.processes):
            try:
                process.wait(timeout=5)
            except subprocess.TimeoutExpired:
                process.kill()
                process.wait()
        for log in self.logs:
            log.close()


def protocol_check(fixture: Fixture, token: str):
    import websocket

    def capture(number: int, quality: str = "preview"):
        camera_id = f"camera-{number}"
        ticket = request(f"{HUB}/api/beszel/cameras/{camera_id}/ticket", {"quality": quality}, token)["ticket"]
        url = f"ws://127.0.0.1:18091/api/beszel/cameras/{camera_id}/stream?t={ticket}"
        connection = websocket.create_connection(
            url, origin=HUB, timeout=15, http_no_proxy=["127.0.0.1", "localhost"]
        )
        output = fixture.directory / f"capture-{number}-{quality}.mp4"
        try:
            connection.send(json.dumps({"type": "mse", "value": CODECS}))
            ready = json.loads(connection.recv())
            assert ready["type"] == "mse" and ready["value"].startswith('video/mp4; codecs="avc1.')
            with output.open("wb") as handle:
                for _ in range(15):
                    fragment = connection.recv()
                    assert isinstance(fragment, bytes), "Expected binary fMP4 media."
                    handle.write(fragment)
        finally:
            connection.close()
        subprocess.run([fixture.ffmpeg, "-v", "error", "-i", str(output), "-frames:v", "1", "-f", "null", "-"], check=True, timeout=15, capture_output=True)
        return {"camera": number, "quality": quality, "bytes": output.stat().st_size, "decoded_frame": True}

    with concurrent.futures.ThreadPoolExecutor(max_workers=4) as executor:
        result = list(executor.map(capture, range(1, 5)))
    result.append(capture(1, "main"))
    wait_count(None, 0)
    return result


def browser_check(auth, artifacts: Path, checks: list[str]):
    from playwright.sync_api import TimeoutError as PlaywrightTimeout, expect, sync_playwright

    browser_errors = []

    def record(check: str):
        checks.append(check)
        (artifacts / "browser-checks.json").write_text(json.dumps(checks, indent=2), encoding="utf-8")
        print(check if check.startswith("SKIP:") else "PASS: " + check, flush=True)

    with sync_playwright() as playwright:
        browser = playwright.chromium.launch(executable_path=executable("CHROME_EXECUTABLE"), headless=True, chromium_sandbox=True)
        context = browser.new_context(
            viewport={"width": 1280, "height": 1200}, color_scheme="dark", locale="en-US", reduced_motion="reduce", accept_downloads=True,
            storage_state={"cookies": [], "origins": [{"origin": HUB, "localStorage": [{"name": "pocketbase_auth", "value": json.dumps(auth)}]}]},
        )
        page = context.new_page()
        page.on("pageerror", lambda error: browser_errors.append(str(error)))
        page.set_default_timeout(15000)

        def decoded(number: int):
            page.wait_for_function("""number => {
                const video = document.querySelector(`video[aria-label="Live view: Test camera ${number}"]`);
                return video && video.videoWidth === 640 && video.videoHeight === 360 && video.readyState >= 2 &&
                    video.getVideoPlaybackQuality().totalVideoFrames >= 3 && video.currentTime > 0;
            }""", arg=number, timeout=20000)

        try:
            page.goto(HUB + "/cameras", wait_until="domcontentloaded")
            expect(page.locator("article")).to_have_count(4)
            for number in range(1, 5):
                expect(page.get_by_role("button", name=f"Play Test camera {number}", exact=True)).to_be_visible()
            wait_count(None, 0)
            record("Four camera tiles start paused with no upstream consumers")
            page.get_by_role("button", name="Play all", exact=True).click()
            for number in range(1, 5):
                decoded(number)
                wait_count(f"camera_{number}", 1)
            page.screenshot(path=str(artifacts / "desktop-live.png"), full_page=True)
            record("Four actual H.264 feeds decode concurrently in Chrome")
            page.get_by_role("button", name="Pause all", exact=True).click()
            wait_count(None, 0)
            page.wait_for_function("() => [...document.querySelectorAll('article video')].every(v => !v.getAttribute('src'))")
            record("Pause all releases every upstream consumer and video source")
            page.get_by_role("button", name="Play Test camera 1", exact=True).click()
            decoded(1)
            page.get_by_role("button", name="Switch Test camera 1 to full quality", exact=True).click()
            wait_count("camera_1_main", 1)
            wait_count("camera_1", 0)
            decoded(1)
            record("Full quality switches to its configured alias and releases preview")
            with page.expect_download() as download_event:
                page.get_by_role("button", name="Save snapshot of Test camera 1", exact=True).click()
            snapshot = artifacts / "camera-snapshot.png"
            download_event.value.save_as(str(snapshot))
            raw = snapshot.read_bytes()
            assert raw[:8] == b"\x89PNG\r\n\x1a\n" and struct.unpack(">II", raw[16:24]) == (640, 360)
            record("Snapshot downloads a 640×360 PNG from the decoded video")
            page.get_by_role("button", name="Pause all", exact=True).click()
            wait_count(None, 0)
            # A tall phone viewport can still contain part of tile 1 when tile 4
            # is visible. Use a shorter viewport and prove the offscreen
            # precondition instead of inferring it from scrolling the last tile.
            page.set_viewport_size({"width": 390, "height": 700})
            page.evaluate("window.scrollTo(0, 0)")
            page.get_by_role("button", name="Play all", exact=True).click()
            decoded(1)
            wait_count("camera_4", 0)
            assert page.evaluate("document.documentElement.scrollWidth <= innerWidth + 2"), "Mobile layout overflows horizontally."
            assert page.get_by_role("heading", name="Test camera 1", exact=True).evaluate(
                "heading => heading.scrollWidth <= heading.clientWidth"
            ), "Mobile camera name is horizontally clipped."
            page.screenshot(path=str(artifacts / "mobile-live.png"))
            page.locator("article").last.scroll_into_view_if_needed()
            page.wait_for_function("() => document.querySelector('article').getBoundingClientRect().bottom <= 0")
            decoded(4)
            wait_count("camera_1_main", 0)
            wait_count("camera_4", 1)
            page.screenshot(path=str(artifacts / "mobile-scrolled.png"))
            record("390px layout fits with an unclipped camera name; scrolling disconnects fully offscreen cameras")
            page.get_by_role("button", name="Pause all", exact=True).click()
            wait_count(None, 0)
            page.set_viewport_size({"width": 1280, "height": 1200})
            page.evaluate("window.scrollTo(0, 0)")
            page.get_by_role("button", name="Play Test camera 1", exact=True).click()
            decoded(1)
            background = context.new_page()
            background.goto("about:blank")
            background.bring_to_front()
            try:
                page.wait_for_function("document.hidden", timeout=2000)
            except PlaywrightTimeout:
                record("SKIP: headless Chrome did not mark the background tab hidden; visibility unit tests remain the coverage")
            else:
                wait_count(None, 0)
                record("Background tab visibility disconnects live streams")
            finally:
                background.close()
                page.bring_to_front()
            decoded(1)
            page.get_by_role("link", name="Home", exact=True).click()
            wait_count(None, 0)
            expect(page.get_by_role("link", name="Open cameras", exact=True)).to_be_visible()
            record("Navigating home stops playback; camera widget starts collapsed")
            page.get_by_role("button", name="Show", exact=True).click()
            page.get_by_role("button", name="Play Test camera 1", exact=True).click()
            decoded(1)
            page.get_by_role("button", name="Hide", exact=True).click()
            wait_count(None, 0)
            record("Home dashboard camera widget plays and disconnects when collapsed")
            page.get_by_role("link", name="Open cameras", exact=True).click()
            page.get_by_role("button", name="Play Test camera 1", exact=True).click()
            decoded(1)
            page.get_by_role("button", name="User Actions", exact=True).click()
            page.get_by_role("menuitem", name="Log Out", exact=True).click()
            wait_count(None, 0)
            expect(page.get_by_role("button", name="Sign in", exact=True)).to_be_visible()
            assert page.evaluate("localStorage.getItem('pocketbase_auth') === null")
            record("Logging out clears authentication and releases active video")
            assert not browser_errors, f"Uncaught browser errors: {browser_errors}"
            return checks
        except Exception as error:
            diagnostic = {"error": str(error), "completed_checks": list(checks)}
            try:
                diagnostic["geometry"] = page.evaluate("""() => ({
                    viewport: {width: innerWidth, height: innerHeight, scrollX, scrollY,
                        documentHidden: document.hidden, devicePixelRatio},
                    document: {width: document.documentElement.scrollWidth,
                        height: document.documentElement.scrollHeight},
                    tiles: [...document.querySelectorAll('article')].map((article, index) => {
                        const rect = article.getBoundingClientRect();
                        const width = Math.max(0, Math.min(rect.right, innerWidth) - Math.max(rect.left, 0));
                        const height = Math.max(0, Math.min(rect.bottom, innerHeight) - Math.max(rect.top, 0));
                        const video = article.querySelector('video');
                        return {index: index + 1, name: article.querySelector('h3')?.textContent,
                            rect: {top: rect.top, right: rect.right, bottom: rect.bottom, left: rect.left,
                                width: rect.width, height: rect.height},
                            viewportIntersectionRatio: rect.width * rect.height ? width * height / (rect.width * rect.height) : 0,
                            status: article.querySelector('output')?.textContent,
                            video: video ? {width: video.videoWidth, height: video.videoHeight,
                                readyState: video.readyState, paused: video.paused,
                                hasSource: Boolean(video.getAttribute('src'))} : null};
                    })
                })""")
            except Exception as diagnostic_error:
                diagnostic["geometry_error"] = str(diagnostic_error)
            try:
                diagnostic["upstream_consumers"] = stream_counts()
            except Exception as diagnostic_error:
                diagnostic["consumers_error"] = str(diagnostic_error)
            (artifacts / "failure-state.json").write_text(json.dumps(diagnostic, indent=2), encoding="utf-8")
            try:
                page.screenshot(path=str(artifacts / "failure.png"))
            except Exception:
                pass
            raise
        finally:
            (artifacts / "browser-errors.json").write_text(json.dumps(browser_errors, indent=2), encoding="utf-8")
            context.close()
            browser.close()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--protocol-only", action="store_true", help="Validate actual video without starting a browser.")
    args = parser.parse_args()
    artifacts = Path(os.environ.get("CAMERA_E2E_ARTIFACTS", "build/camera-e2e")).resolve()
    artifacts.mkdir(parents=True, exist_ok=True)
    report = {"synthetic_sources_only": True, "passed": False, "protocol": [], "browser": []}
    try:
        with tempfile.TemporaryDirectory(prefix="tnylab-camera-e2e-") as temporary:
            fixture = Fixture(Path(temporary), artifacts)
            try:
                auth = fixture.prepare()
                report["protocol"] = protocol_check(fixture, auth["token"])
                print("PASS: authenticated catalog, four concurrent decodable H.264 streams, full quality, and cleanup.", flush=True)
                if not args.protocol_only:
                    browser_check(auth, artifacts, report["browser"])
                report["passed"] = True
            finally:
                fixture.close()
    finally:
        (artifacts / "summary.json").write_text(json.dumps(report, indent=2), encoding="utf-8")


if __name__ == "__main__":
    main()
