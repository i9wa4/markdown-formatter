#!/usr/bin/env python3
"""Write the pinned Nix release data from a GoReleaser checksums file."""

import argparse
import json
import re
from pathlib import Path


PLATFORMS = {
    "aarch64-darwin": "darwin_arm64",
    "x86_64-darwin": "darwin_amd64",
    "x86_64-linux": "linux_amd64",
    "aarch64-linux": "linux_arm64",
}


def release_data(tag: str, checksums: str) -> dict:
    if not re.fullmatch(r"v[0-9]+\.[0-9]+\.[0-9]+", tag):
        raise ValueError(f"unsupported release tag: {tag!r}")
    version = tag[1:]
    hashes = {}
    for line in checksums.splitlines():
        fields = line.split()
        if len(fields) != 2 or not re.fullmatch(r"[0-9a-fA-F]{64}", fields[0]):
            raise ValueError(f"invalid checksum line: {line!r}")
        filename = fields[1].lstrip("*")
        if filename in hashes:
            raise ValueError(f"duplicate release asset: {filename}")
        hashes[filename] = fields[0].lower()

    assets = {}
    for system, platform in PLATFORMS.items():
        filename = f"markdown-formatter_{version}_{platform}.tar.gz"
        if filename not in hashes:
            raise ValueError(f"missing release asset: {filename}")
        assets[system] = {"filename": filename, "sha256": hashes[filename]}
    return {"version": version, "assets": assets}


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("tag", help="published stable release tag, for example v0.1.2")
    parser.add_argument("checksums", type=Path, help="downloaded checksums.txt")
    parser.add_argument("output", type=Path, help="Nix release data JSON to update")
    args = parser.parse_args()
    data = release_data(args.tag, args.checksums.read_text(encoding="utf-8"))
    args.output.write_text(json.dumps(data, indent=2) + "\n", encoding="utf-8")


if __name__ == "__main__":
    main()
