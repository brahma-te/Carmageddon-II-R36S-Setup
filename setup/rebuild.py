"""Rebuild from the Linux source snapshot delivered in C2-R36S-Source.zip."""
from hashlib import sha256
from pathlib import Path
import os
import subprocess
import sys

ROOT = Path(__file__).resolve().parents[1]
ENGINE = ROOT/"engine"
if not (ENGINE/"sources/SHA256SUMS").exists():
    raise SystemExit("Extract C2-R36S-Source.zip including the engine folder. See BUILD.md.")
if (ENGINE/"build/source").exists():
    raise SystemExit("Keep your edited build/source. Rebuild in a fresh extraction.")
subprocess.run(["sha256sum","--strict","--quiet","-c","SOURCE.sha256"],cwd=ROOT,check=True)
subprocess.run(["bash","-c",r"""
set -eo pipefail
(cd sources && sha256sum --strict --quiet -c SHA256SUMS)
mkdir -p build
cp -a sources build/source
bash tools/bootstrap-sdk.sh
source tools/sdk-env.bash
bash tools/build-sdl.sh
bash tools/build.sh -G Ninja
"""],cwd=ENGINE,env=dict(os.environ,JOBS=os.getenv("JOBS","4")),check=True)

sys.path.insert(0, str(ENGINE/"tools"))
import package as engine_package

# Only static r22 components, rebuilt binaries and license texts.
p = engine_package
payload = {k:(p.PORT/k).read_bytes() for k in p.STATIC}
payload.update(p.license_files())
payload[p.VERSION] = (ENGINE/"VERSIONS.txt").read_bytes()
payload[p.HASHES] = p.manifest(payload)
p.DIST.mkdir(parents=True,exist_ok=True)
path = p.DIST/p.PACK
p.archive(path,payload,p.EXEC)
os.environ["PATH"] = str(ENGINE/"build/sdk/host/usr/bin")+os.pathsep+os.environ["PATH"]
p.verify_package(path,payload)
print(sha256(path.read_bytes()).hexdigest(),path,flush=True)
subprocess.run([sys.executable,ROOT/"setup/build.py",path,"--local-rebuild"],cwd=ROOT,check=True)
