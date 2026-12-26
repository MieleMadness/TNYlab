"""Assemble and verify the two-hub CI preview. Run from a clean checkout."""

import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import zipfile

BUILD = Path("build/cameras")
SITE = Path("internal/site/dist")
ARCHIVE = Path("build/tnylab-cameras-preview.zip")
HUB = "github.com/henrygd/beszel/internal/cmd/hub"
LEGAL = re.compile(r"^(licen[cs]es?|notices?|copying|copyright|authors|patents|edl|epl)([._-]|$)", re.I)


def command(*args, **env):
    return subprocess.check_output(args, text=True, env={**os.environ, **env}).strip()


def require(condition, message):
    if not condition:
        raise SystemExit(message)


def sha256(data):
    return hashlib.sha256(data).hexdigest()


def legal_text(label, root, packages):
    """Collect root and package-specific notices, including those in ancestor directories."""
    dirs = {root}
    for directory in packages:
        directory.relative_to(root)
        while directory != root:
            dirs.add(directory)
            directory = directory.parent
    files = sorted(
        path for directory in dirs for path in directory.iterdir()
        if path.is_file() and LEGAL.match(path.name) and path.suffix.lower() not in {".go", ".py"}
    )
    require(any(p.name.lower().startswith(("license", "licence", "copying")) for p in files),
            f"Missing license for {label}")
    sections = [f"===== {label} ====="]
    for file in files:
        text = file.read_text(encoding="utf-8-sig").strip()
        require(text, f"Empty notice in {label}")
        sections.append(f"--- {file.relative_to(root)} ---\n{text}")
    return "\n\n".join(sections)


def go_notices(binary, target, revision):
    """Match compiler-reported modules to the exact target's downloaded source tree."""
    info = json.loads(command("go", "version", "-m", "-json", str(binary)))
    settings = {s["Key"]: s["Value"] for s in info["Settings"]}
    expected = {
        "GOOS": target, "GOARCH": "amd64", "CGO_ENABLED": "0",
        "-trimpath": "true", "-tags": "no_self_update",
        "vcs.revision": revision, "vcs.modified": "false",
    }
    require(info["Path"] == HUB and info["GoVersion"] == command("go", "env", "GOVERSION"),
            f"Wrong command or Go toolchain for {binary}")
    for key, value in expected.items():
        require(settings.get(key) == value, f"Unexpected {key} for {binary}")
    root = Path(command("go", "env", "GOROOT"))
    std = set()
    modules = {}
    template = ('{{if .Standard}}std|{{.Dir}}{{else if and .Module (not .Module.Main)}}'
                '{{.Module.Path}}|{{.Module.Version}}|{{.Module.Sum}}|{{.Module.Dir}}|{{.Dir}}{{end}}')
    lines = command("go", "list", "-mod=readonly", "-deps", "-tags", "no_self_update",
                    "-f", template, "./internal/cmd/hub", GOOS=target, GOARCH="amd64", CGO_ENABLED="0")
    for line in lines.splitlines():
        if line.startswith("std|"):
            std.add(Path(line[4:]))
        elif line:
            name, version, checksum, base, package = line.split("|")
            modules.setdefault((name, version, checksum), (Path(base), set()))[1].add(Path(package))
    sections = [legal_text(info["GoVersion"], root, std)]
    require(info["Deps"], f"No modules in {binary}")
    for dep in info["Deps"]:
        key = (dep["Path"], dep["Version"], dep.get("Sum"))
        require("Replace" not in dep and key[2] and key in modules, f"Unmatched build dependency {key}")
        sections.append(legal_text(" ".join(key), *modules[key]))
    print(f"{binary.name}: {len(info['Deps'])} module records plus the Go runtime")
    return ("\n\n".join(sections) + "\n").encode()


def main():
    require(not command("git", "status", "--porcelain"), "Use a clean checkout for the preview")
    revision = command("git", "rev-parse", "HEAD")
    require(revision == os.environ.get("GITHUB_SHA", revision), "Wrong checkout")
    command("go", "mod", "verify")
    templates = ("README.md", "compose.yaml", "go2rtc.example.yaml", "cameras.example.json", ".env.example")
    paths = ["LICENSE", "THIRD-PARTY-NOTICES.md", "docs/cameras.md", "docs/cameras-preview.md"]
    paths.extend("supplemental/docker/cameras/" + f for f in templates)
    assets = command("git", "ls-files", "licenses/assets/*.txt").splitlines()
    require(assets, "Missing asset licenses")
    # Read tracked source bytes, never a directory of completed camera settings.
    files = {p: subprocess.check_output(["git", "show", f"HEAD:{p}"]) for p in paths + assets}
    files["README.md"] = files["docs/cameras-preview.md"]
    web = (SITE / "static/notices.txt").read_bytes()
    for path in assets + ["LICENSE", "THIRD-PARTY-NOTICES.md"]:
        require(files[path].rstrip() in web, f"Missing frontend notice: {path}")
    files["notices/frontend.txt"] = web
    for target in ("linux", "windows"):
        name = f"tnylab-{target}-amd64" + (".exe" if target == "windows" else "")
        binary = BUILD / name
        files[f"notices/go-{target}-amd64.txt"] = go_notices(binary, target, revision)
        files[name] = binary.read_bytes()
        require(web in files[name], f"Mismatched embedded frontend notices in {name}")
    files["SOURCE-CODE.md"] = (
        f"# TNYlab camera CI preview\n\nSource revision [{revision}](https://github.com/MieleMadness/TNYlab/tree/{revision}).\n\n"
        f"Both hubs use {command('go', 'env', 'GOVERSION')}, Node {command('node', '--version')} "
        f"and npm {command('npm', '--version')}. See the [build recipe]"
        f"(https://github.com/MieleMadness/TNYlab/blob/{revision}/.github/workflows/cameras.yml).\n\n"
        "The notices directory lists linked Go modules by target with module checksums, and the bundled frontend "
        "packages and assets. Module paths and versions identify sources in the Go module proxy. The npm lockfile "
        "records package sources and integrity values. The companion image is pulled separately. "
        "No Windows monitoring agent, setup helper or private runtime configuration is included.\n"
    ).encode()
    files["SHA256SUMS.txt"] = "".join(f"{sha256(files[p])}  {p}\n" for p in sorted(files)).encode()
    with zipfile.ZipFile(ARCHIVE, "w", compression=zipfile.ZIP_DEFLATED) as archive:
        for name, data in sorted(files.items()):
            archive.writestr(name, data)
    with zipfile.ZipFile(ARCHIVE) as archive:
        require(archive.namelist() == sorted(files), "Unexpected preview inventory")
        for name, data in files.items():
            require(archive.read(name) == data, f"Archive mismatch: {name}")
    digest = sha256(ARCHIVE.read_bytes())
    ARCHIVE.with_suffix(".zip.sha256").write_text(f"{digest}  {ARCHIVE.name}\n")
    print(f"{len(files)} verified entries in {ARCHIVE.name}, SHA256 {digest}")


if __name__ == "__main__":
    main()
