"""Licence texts vendored in tools/licence_texts/ for crates whose published package carries no licence file.

tools/licence_texts/INDEX.json lists each package with its folder, files and source: "upstream" (the file in the
crate's repository, at the published commit unless a later ref is named) or "reconstructed" (no file exists upstream,
so the SPDX standard text with the holders the crate's metadata names). Used by tools/notices.py and
tools/collect_licenses.py.
"""

from __future__ import annotations

import json
import os

TOOLS = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.join(TOOLS, "licence_texts")
INDEX = os.path.join(ROOT, "INDEX.json")
SOURCE_FILE = "SOURCE.txt"


def load(index: str = INDEX) -> dict[tuple[str, str, str], dict]:
    """The vendored packages keyed by (ecosystem, name, version); empty when there is no index."""
    if not os.path.isfile(index):
        return {}
    with open(index, encoding="utf-8") as handle:
        packages = json.load(handle)["packages"]
    return {(p["ecosystem"], p["name"], p["version"]): p for p in packages}


def folder(entry: dict) -> str:
    return os.path.join(ROOT, *entry["folder"].split("/"))


def files(entry: dict) -> list[tuple[str, str]]:
    """The licence texts of a vendored package as (file name, text), SOURCE.txt left out."""
    texts = []
    for name in sorted(n for n in entry["files"] if n != SOURCE_FILE):
        with open(os.path.join(folder(entry), name), encoding="utf-8", errors="replace") as handle:
            texts.append((name, handle.read()))
    return texts


def note(entry: dict) -> str:
    """One line naming where the vendored texts come from."""
    source = entry["source"]
    where = f"tools/licence_texts/{entry['folder']}/{SOURCE_FILE}"
    if source["kind"] == "reconstructed":
        spdx = " and ".join(source["spdx"])
        holders = ", ".join(source.get("holders", [])) or "no holders"
        return (
            f"The published crate carries no licence file and its repository has none; the text below is reconstructed "
            f"from the SPDX {spdx} text (spdx/license-list-data {source['spdx_ref']}) with the holders named by "
            f"{source.get('holders_from', 'its metadata')} ({holders}); see {where}."
        )
    later = f", some added upstream after this release at {', '.join(source['extra_refs'])}" if source.get("extra_refs") else ""
    return (
        f"The published crate carries no licence file; the texts below are the upstream files from {source['repository']} "
        f"at {source['ref']}{later}: {' '.join(source['urls'])} (see {where})."
    )
