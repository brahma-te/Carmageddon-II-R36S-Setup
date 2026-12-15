"""Build offline installers from an audited copy of the open r19 port. No game input."""
import argparse
import gzip
from hashlib import sha256
from io import BytesIO
import os
from pathlib import Path
import shutil
import stat
import subprocess
import tarfile
import tempfile
from zipfile import ZipFile, ZipInfo, ZIP_DEFLATED

HERE = Path(__file__).resolve().parent
ROOT = HERE.parent
NAME = "Carmageddon II - R36S.sh"
OFFICIAL = "47c2fe63f67642290eed26f3826a2f4ba3e32c5ef372af77c3f25461ad3a4972"
DATE = (2026, 12, 16, 0, 0, 0)
EPOCH = 1797372000  # 2026-12-16 00:00 in Kyiv
GO_FILES = ("go.mod", "desktop.go", "ui_linux.go", "ui_windows.go", "data.go",
            "handheld.go", "icon.go", "data_test.go")
ROOT_NAME = "C2 R36S Setup/"


def digest(b):
    return sha256(b).hexdigest()


def manifest(data):
    return "".join(f"{digest(b)}  {n}\n" for n, b in sorted(data.items())).encode()


def require(ok, message):
    if not ok:
        raise ValueError(message)


def archive(data, executables):
    output = BytesIO()
    with ZipFile(output, "w") as z:
        for name, body in sorted(data.items()):
            info = ZipInfo(name, DATE)
            info.create_system = 3
            mode = 0o755 if name in executables else 0o644
            info.external_attr = (stat.S_IFREG | mode) << 16
            z.writestr(info, body, compress_type=ZIP_DEFLATED, compresslevel=9)
    return output.getvalue()


def tarball(data, executable):
    output = BytesIO()
    with gzip.GzipFile(fileobj=output, mode="wb", mtime=EPOCH) as raw, tarfile.open(
            fileobj=raw, mode="w", format=tarfile.GNU_FORMAT) as tf:
        for path, body in sorted(data.items()):
            entry = tarfile.TarInfo(name=path)
            entry.size, entry.mtime = len(body), EPOCH
            entry.mode = 0o755 if path == executable else 0o644
            tf.addfile(entry, BytesIO(body))
    return output.getvalue()


def compile_go(tmp, system, arch, handheld=False):
    env = dict(os.environ, GOOS=system, GOARCH=arch, CGO_ENABLED="1" if
               system == "linux" and not handheld else "0",
               GOPROXY="off", GOWORK="off", GOTOOLCHAIN="local")
    flags = "-s -w -buildid=" + (" -H windowsgui" if system == "windows" else "")
    cmd = ["go", "build", "-trimpath", "-buildvcs=false", "-ldflags", flags]
    if handheld:
        cmd.extend(["-tags", "handheld"])
    dest = tmp / f"{system}-{arch}"
    subprocess.run(cmd + ["-o", str(dest), "."], cwd=tmp, check=True, env=env)
    return dest.read_bytes()


def prepare_port(tmp, port, allow_rebuild=False):
    if not allow_rebuild:
        require(digest(port.read_bytes()) == OFFICIAL, "Use the official 0.81-r19 ZIP")
    with ZipFile(port) as z:
        files = {n: z.read(n) for n in z.namelist()}
        require(len(z.namelist()) == len(files) == 18, "Unexpected engine archive")
    src = "carpocalypse2/"
    require(files.pop(src+"SHA256SUMS") == manifest(files), "Bad port checksums")
    require(b"0.81-r19" in files[src+"VERSIONS.txt"], "Wrong version")
    require(all("/gamedata/" not in k or k.endswith("/gamedata/README.md") for k in files),
            "Game data must stay outside this package")
    exe = compile_go(tmp, "linux", "arm64", True)
    app = "c2r36s/app/"
    data = {app+k:files[src+k] for k in ("bin/carpocalypse2", "lib/libSDL3.so.0",
                                         "env.bash", "VERSIONS.txt")}
    data[app+"bin/prepare"] = exe
    # The engine and its SDL3 build stay byte-identical. Only the wrapper paths change.
    original = files["Carpocalypse 2.sh"].decode()
    require('/carpocalypse2"' in original and 'cd -- "$root/gamedata"' in original, "Review launcher")
    script = original.replace('/carpocalypse2" &&', '" &&').replace(
        '"$root/gamedata"', '"$root/../gamedata"').replace('"$root/game.log"', '"$root/../game.log"')
    require('root="$(cd -- "$(dirname -- "$0")" && pwd -P)"' in script, "Unexpected launcher path")
    data[app+"run.bash"] = script.encode()
    data[NAME] = (HERE/"first-run.bash").read_bytes()
    for script_name in (NAME, app+"run.bash", app+"env.bash"):
        subprocess.run(["bash", "-n"], input=data[script_name], check=True)
    for item in ("port.json", "gameinfo.xml"):
        data["c2r36s/"+item] = (HERE/item).read_bytes()
    data["c2r36s/data/PUT GOG GAME HERE.txt"] = (HERE/"PORTS.txt").read_bytes()
    data["c2r36s/README.md"] = (ROOT/"README.md").read_bytes()
    data["c2r36s/NOTICE.md"] = (ROOT/"NOTICE.md").read_bytes()
    notices = {k[len(src):]:v for k,v in files.items() if k.startswith(src+"licenses/")}
    require(len(notices)==8, "Missing third-party notices")
    for k in ("BRender-LICENSE.txt", "Go-LICENSE.txt"):
        notices["licenses/"+k] = (HERE/k).read_bytes()
    data.update({"c2r36s/"+k:v for k,v in notices.items()})
    data["c2r36s/app/SHA256SUMS"] = manifest({k:v for k,v in data.items() if k.startswith(app)})
    return archive(data, {NAME, app+"bin/prepare", app+"bin/carpocalypse2", app+"lib/libSDL3.so.0"}), notices


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("engine", type=Path, help="r19 port ZIP without any GOG assets")
    ap.add_argument("--local-rebuild", action="store_true",
                    help="Use a locally rebuilt r19 from the supplied sources, with a different compiler hash")
    ap.add_argument("--out", type=Path, default=ROOT/"build"/"dist")
    args = ap.parse_args()
    args.out.mkdir(exist_ok=True, parents=True)
    with tempfile.TemporaryDirectory(prefix="r36s-setup-") as td:
        tmp = Path(td)
        for k in GO_FILES:
            shutil.copyfile(HERE/k, tmp/k)
        pm, notices = prepare_port(tmp, args.engine, args.local_rebuild)
        (tmp/"payload.zip").write_bytes(pm)
        subprocess.run(["go","test","-count=1","."], cwd=tmp,check=True)
        windows = compile_go(tmp, "windows", "amd64")
        linux = compile_go(tmp, "linux", "amd64")
    base = {ROOT_NAME+k:v for k,v in notices.items()}
    base[ROOT_NAME+"START HERE.txt"] = (HERE/"START.txt").read_bytes()
    base[ROOT_NAME+"NOTICE.md"] = (ROOT/"NOTICE.md").read_bytes()
    base[ROOT_NAME+"GOG/PUT GAME HERE.txt"] = b"Optional: paste your installed GOG game folder here, then open Prepare R36S.\n"
    win, lin = ROOT_NAME+"Prepare R36S.exe", ROOT_NAME+"Prepare R36S"
    outputs = {
        "c2r36s.zip": pm,
        "C2-R36S-Windows.zip": archive({**base,win:windows},{win}),
        "C2-R36S-Linux.tar.gz": tarball({**base,lin:linux},lin),
    }
    for n,b in outputs.items():
        (args.out/n).write_bytes(b)
        print(digest(b),len(b),n)


if __name__ == "__main__":
    main()
