# Notices and source

This unofficial installer prepares a native ARM64 port of [Carpocalypse2](https://github.com/Link4Electronics/Carpocalypse2/tree/dbe50604a21df448b4a93086d2e5f0d182829a40) for R36S with dArkOSen. The project is independent of GOG, PortMaster, Stainless Software and the game's rights holders. All trademarks belong to their respective owners. Thanks to the original developers, the Carpocalypse2 contributors and PortMaster maintainers.

The installer source is provided under GNU GPL version 3. The engine uses the GNU GPL version 3. See LICENSE or the copy in the licenses directory. The R36S patch dated 2026-12-15 changes the renderer, controls, sound, physics, game logic and frame timing. Setup 1 dated 2026-12-16 adds local import, packaging, launcher paths and artwork handling. Original copyright notices are preserved.

[Download the corresponding source for Setup 1](https://github.com/brahma-te/Carmageddon-II-R36S-Setup/releases/download/v0.81-r19-setup.1/C2-R36S-Source.zip) from the same release as the binaries. It includes the adapted Linux source, the full patch against 0.81, build scripts, installer source and notices. See BUILD.md for rebuilding. The engine and installer are provided without warranty to the extent permitted by law.

The binary packages carry the applicable notices for Carpocalypse2, [BRender](https://github.com/foone/BRender-v1.3.2), [SDL 3.4.16](https://github.com/libsdl-org/SDL/tree/fa2c02bb6e21974a89ea9824bc53c9932abe5f9c), libsmacker, libtiff, zlib, stb_vorbis, Khronos, glad and the Go runtime. The Linux desktop helper dynamically uses the system GTK 3 library. The complete libsmacker source is included in the engine sources and can be rebuilt and relinked with the engine.

The original game, its Windows executables, icon, music, saved games and other proprietary assets are excluded from this distribution. Use only your own legally obtained installation in accordance with its terms. Artwork is derived locally from your copy when available. Keep prepared game folders, screenshots and personal archives private.
