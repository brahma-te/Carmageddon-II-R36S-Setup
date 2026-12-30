# Rebuild the offline installers

Use [C2-R36S-Source.zip](https://github.com/brahma-te/Carmageddon-II-R36S-Setup/releases/download/v0.81-r22/C2-R36S-Source.zip) to rebuild the r22 release. It includes the engine, setup tools and the exact documentation embedded in the installers. GitHub’s automatic source archives contain only this setup repository. The [v0.81-r22 tag](https://github.com/brahma-te/Carmageddon-II-R36S-Setup/tree/v0.81-r22) matches the setup files in the complete archive. The main branch also contains updated download links and test results.

## Build everything

Use Ubuntu 24.04 x86-64 or Ubuntu 24.04 on WSL2. Extract the source archive inside your Linux home folder, keeping its directory structure. You need internet for Ubuntu packages and the pinned SDL source. The build does not read your installed game files.

```bash
sudo apt update
sudo apt install build-essential ca-certificates git python3 unzip golang-go libgtk-3-0t64
cd ~/C2-R36S-Source
python3 -B setup/rebuild.py
```

The script checks SOURCE.sha256, copies the included Linux tree, fetches the Ubuntu cross-compiler packages into engine/build/sdk and builds SDL and the port. It verifies the internal ARM64 ZIP, runs the installer tests, then emits all three packages under build/dist. Run as a regular user. Set JOBS=2 on a small machine. Start in a fresh extraction to avoid replacing edited code.

- Engine baseline [Carpocalypse2 0.81](https://github.com/Link4Electronics/Carpocalypse2/tree/dbe50604a21df448b4a93086d2e5f0d182829a40). See engine/upstream.lock.json, engine/patches/r36s.patch and the already adapted engine/sources tree.
- [SDL 3.4.16](https://github.com/libsdl-org/SDL/tree/fa2c02bb6e21974a89ea9824bc53c9932abe5f9c) is fetched from its upstream repository. The engine sources also include the C code for libsmacker, libtiff and zlib.
- The helper uses Go 1.22 or newer, the standard library, Windows system dialogs and Linux GTK 3. The handheld importer is a static Linux ARM64 binary. No app store, telemetry or network request is involved at install time.
- To modify the engine, verify an unmodified extraction first. Work in a separate copy. After reviewing changes, update the affected checksums in engine/sources/SHA256SUMS and SOURCE.sha256 before a local rebuild. Identify changed builds as your own.

## Repackage the original port

If you already have the verified, data-free r22 ZIP, only the setup code is needed.

```bash
python3 setup/build.py /path/to/Carmageddon-II-R36S-dArkOSen-0.81-r22.zip
```

The packaging command checks the local r22 digest by default. The rebuild path allows the compiler output to differ and still checks the selected components and the archive manifest. A different Go compiler, linker or Ubuntu update may change binary hashes.

## Publishing

Release binaries together with the corresponding complete source archive, license texts, change notices and checksums. Keep the source at the same access level as the binaries. Never use a populated games card, an installed PC game or the generated READY directory as release input. [NOTICE.md](NOTICE.md) explains the origins of the components.
