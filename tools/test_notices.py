"""THIRD-PARTY-NOTICES.txt: tools/notices.py --check passes on the committed file and fails when a component that ships
is left out or loses its licence text, the file reads back as written, and the desktop app installs it."""

import importlib.util
import json
import subprocess
import sys
from pathlib import Path

import pytest

ROOT = Path(__file__).resolve().parent.parent
SCRIPT = ROOT / "tools" / "notices.py"
FILE = ROOT / "THIRD-PARTY-NOTICES.txt"


@pytest.fixture(scope="module")
def notices():
    spec = importlib.util.spec_from_file_location("formnet_notices", SCRIPT)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def _without(text, header):
    head = text.index(f"\n{header}\n")
    stop = text.index("\n" + "=" * 78 + "\n", head + 1)
    return text[:head] + text[stop:]


def test_the_check_passes_on_the_committed_file():
    done = subprocess.run([sys.executable, str(SCRIPT), "--check"], capture_output=True, text=True, timeout=600, check=False)
    assert done.returncode == 0, done.stdout + done.stderr
    assert "cover everything that ships" in done.stdout


def test_every_kind_that_ships_is_listed_with_its_licence_text(notices):
    sections = notices.parse(FILE.read_text(encoding="utf-8"))
    assert {s.kind for s in sections} == {"runtime", "go", "npm", "crate"}
    names = {(s.kind, s.name) for s in sections}
    for wanted in [("runtime", "go"), ("go", "golang.org/x/sys"), ("go", "github.com/klauspost/compress"), ("npm", "@fontsource/inter"), ("crate", "tauri")]:
        assert wanted in names
    compress = next(s for s in sections if s.name == "github.com/klauspost/compress")
    assert {"LICENSE", "internal/snapref/LICENSE", "zstd/internal/xxhash/LICENSE.txt"} <= {name for name, _body in compress.files}


@pytest.mark.parametrize("header", ["crate: tauri", "go: github.com/creack/pty", "npm: @xterm/xterm", "runtime: go"])
def test_the_check_fails_when_a_component_that_ships_is_left_out(notices, tmp_path, header):
    text = FILE.read_text(encoding="utf-8")
    line = next(found for found in text.split("\n") if found.startswith(header + " "))
    edited = tmp_path / "notices.txt"
    edited.write_text(_without(text, line), encoding="utf-8")
    problems = notices.check(str(edited))
    assert any(header.split(": ", 1)[1] in problem for problem in problems), problems


def test_the_check_fails_when_a_listed_component_lost_its_licence_text(notices, tmp_path):
    sections = notices.parse(FILE.read_text(encoding="utf-8"))
    stripped = [
        notices.Section(s.kind, s.name, s.version, s.licence, s.source, [] if s.name == "github.com/coder/websocket" else s.files, notices.MISSING if s.name == "github.com/coder/websocket" else s.note)
        for s in sections
    ]
    edited = tmp_path / "notices.txt"
    edited.write_text(notices.render(stripped), encoding="utf-8")
    assert any(p.startswith("go github.com/coder/websocket") and "no licence text" in p for p in notices.check(str(edited)))


def test_the_file_reads_back_as_it_was_written(notices):
    text = FILE.read_text(encoding="utf-8")
    assert notices.render(notices.parse(text)) == text


def test_a_missing_file_is_a_problem(notices, tmp_path):
    assert notices.check(str(tmp_path / "absent.txt"))


def test_the_desktop_app_installs_it():
    resources = json.loads((ROOT / "src-tauri" / "tauri.conf.json").read_text(encoding="utf-8"))["bundle"]["resources"]
    assert resources.get("../THIRD-PARTY-NOTICES.txt") == "THIRD-PARTY-NOTICES.txt"


def test_no_listed_component_is_left_without_its_licence_text(notices):
    bare = [f"{s.kind} {s.name} {s.version}" for s in notices.parse(FILE.read_text(encoding="utf-8")) if not s.files]
    assert bare == []


def test_vendored_texts_are_used_and_name_their_source(notices):
    vendored = notices.notices_vendored.load()
    assert vendored
    sections = {(s.kind, s.name, s.version): s for s in notices.parse(FILE.read_text(encoding="utf-8"))}
    for (_ecosystem, name, version), entry in vendored.items():
        section = sections.get(("crate", name, version))
        if section is None:
            continue
        assert section.files == [(file, body.rstrip("\n") + "\n") for file, body in notices.notices_vendored.files(entry)]
        assert f"tools/licence_texts/{entry['folder']}/SOURCE.txt" in section.note
        if entry["source"]["kind"] == "reconstructed":
            assert "reconstructed from the SPDX" in section.note
        else:
            assert entry["source"]["ref"] in section.note


def test_every_vendored_folder_holds_its_files_and_a_source(notices):
    for entry in notices.notices_vendored.load().values():
        folder = Path(notices.notices_vendored.folder(entry))
        assert sorted(p.name for p in folder.iterdir()) == sorted(entry["files"])
        assert "SOURCE.txt" in entry["files"]


def test_the_check_fails_when_a_vendored_text_was_not_used(notices, tmp_path):
    sections = notices.parse(FILE.read_text(encoding="utf-8"))
    stripped = [
        notices.Section(s.kind, s.name, s.version, s.licence, s.source, [] if s.name == "selectors" else s.files, notices.CRATE_NOTES["no-files"] if s.name == "selectors" else s.note)
        for s in sections
    ]
    edited = tmp_path / "notices.txt"
    edited.write_text(notices.render(stripped), encoding="utf-8")
    assert any(p.startswith("crate selectors") and "tools/licence_texts" in p for p in notices.check(str(edited)))
