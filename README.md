# Carmageddon II on R36S · 0.81-r22

**[Download for PortMaster](https://github.com/brahma-te/Carmageddon-II-R36S-Setup/releases/download/v0.81-r22/c2r36s.zip)** · **[Windows](https://github.com/brahma-te/Carmageddon-II-R36S-Setup/releases/download/v0.81-r22/C2-R36S-Windows.zip)** · **[Linux](https://github.com/brahma-te/Carmageddon-II-R36S-Setup/releases/download/v0.81-r22/C2-R36S-Linux.tar.gz)**

[Українська інструкція](README.uk.md) · [Source and build tools](https://github.com/brahma-te/Carmageddon-II-R36S-Setup/releases/download/v0.81-r22/C2-R36S-Source.zip) · [SHA-256](https://github.com/brahma-te/Carmageddon-II-R36S-Setup/releases/download/v0.81-r22/SHA256SUMS.txt)

Unofficial offline setup for **R36S with dArkOSen**. Bring your own installed copy of Carmageddon II ([GOG](https://www.gog.com/en/game/carmageddon_2_carpocalypse_now) tested by the maintainer; Steam reported working by a player). Choose **one** method below. Each download includes the open-source ARM64 engine. No command line, Python or internet connection is needed to prepare the game.

**Game editions.** GOG is the maintainer-tested edition. [One player reported the Steam edition working with r22](https://www.reddit.com/r/R36S/comments/1yubemk/carmageddon_ii_running_natively_on_r36s/); the exact Steam build, installation method and optional assets have not been independently verified. You do not need to buy another copy just to try the port. The existing r22 setup may still label the game folder “GOG”; select your installed game folder regardless of edition.

**New in r22.** Repeated hits deepen dents and deform nearby panels, pillars and the roof. Wheels move with the damaged frame. Each car retains its own stiffness. Panels may fly off a wreck. An extreme hit can split an opponent in two. Detached sections do not block the road. Hold **L1** to repair your car. To cap it at **30 FPS**, go to **Options → Settings → Graphics → FPS LIMIT → 30**. Choose **UNLIMITED** to remove the cap.

**Performance.** On one R36S plugged into power, an automated 10-minute drive on City averaged **58 FPS**. Individual frames can take longer. [Tests and limitations](STATUS.md)

**Occasional glitch.** The car can fall through the road. Press **A** to recover a stuck car.

**Updating an existing c2r36s installation?** Back up the launcher and the entire `ports/c2r36s` folder first. Extract `c2r36s.zip` into `ports`, merging folders and replacing the port files. Keep `c2r36s/gamedata` (including saves) and `c2r36s/data` intact.

**Install your game on a PC first.** Use the folder containing `DATA` and `DATA.TWT`. Keep `carma2.exe` there for the original menu icon and `MUSIC` for the soundtrack. An installer alone will not work. The Windows game is never run by this tool.

## PortMaster on the handheld

1. Extract **c2r36s.zip** directly into the active **ports** folder. On the tested R36S that is `/roms/ports`. Alternatively, place the unopened ZIP in `ports/autoinstall` and start PortMaster once. [Offline installation guide](https://portmaster.games/installation/installing-ports/).
2. Copy the **installed game folder** into `ports/c2r36s/data/`. Leave about 400 MB free **after** copying it.
3. Refresh the games list or restart the console. Launch **Ports → Carmageddon II - R36S**. The first launch prepares and checks your files, then starts the game. Use the same menu entry every time.

**First launch.** Allow roughly a minute for the initial import. On one R36S with dArkOSen, two clean installs of r19 took 44 and 48 seconds from starting the launcher to the game’s main menu. The GOG files were already on the card. Leave the handheld on while it prepares the files. Card speed can change the wait. Later launches skip this step.

```text
ports/
├── Carmageddon II - R36S.sh
└── c2r36s/
    ├── app/
    └── data/
        └── Carmageddon 2 Carpocalypse Now/
            ├── DATA/
            │   └── DATA.TWT
            ├── DATA.TWT
            ├── carma2.exe
            └── MUSIC/
```

Pasting the contents of the game folder directly into `data` works too. Keep both different `DATA.TWT` files. After import the game uses `c2r36s/gamedata`. The input stays in `data`. The port does not replace an older `carpocalypse2` installation or import a PC save. **Back up gamedata before reinstalling or uninstalling.**

## Windows or Linux

1. Extract the entire setup archive into a writable folder on your PC. Open **Prepare R36S**.
2. Choose the installed game folder. You can also put the whole game folder inside **GOG** before starting the tool.
3. When it finishes, copy **both items** in **READY → ports** into the **ports** folder on your games card. If a folder named `c2r36s` is already there, back it up first.
4. Safely eject the card. Insert it into the powered-off R36S and start **Ports → Carmageddon II - R36S**.

Use a 64-bit Windows PC or a 64-bit x86 Linux desktop with GTK 3. On Linux, extract to your home folder and allow the file to run in Properties → Permissions if needed. Allow about 400 MB of free space on the PC and the card. A repeat run creates **READY 2**, **READY 3**, and so on. The setup never writes to your original installation or picks a card for you.

## Play

| Control | Action |
| --- | --- |
| D-pad, A, B | Navigate, confirm, go back |
| Left stick up / down | Accelerate / brake and reverse |
| Right stick left / right | Steer |
| A in a race | Recover car |
| L1 / R1 | Repair / handbrake |
| L3 / L2 | Select / use a power-up |
| Start or Select | Pause |
| Hold Select + Start for one second | Exit to Ports |

## If it returns to Ports

Check `c2r36s/setup.log` after a failed import and `c2r36s/game.log` after a failed game launch. Check the free space, the two DATA.TWT files and write access. Fix the input and start the same entry again. If a partial or older `gamedata` folder already exists, keep a backup and move it aside before retrying. Never delete your only save.

The icon is read locally from the installed game launcher if it has the supported 32×32 icon. Its display depends on your frontend and theme. The launcher leaves global gamelist.xml untouched. No screenshot, original icon, game data or music is included in these downloads.

## What runs on the R36S

- **Engine.** [Carpocalypse2 0.81](https://github.com/Link4Electronics/Carpocalypse2/tree/dbe50604a21df448b4a93086d2e5f0d182829a40) with the r22 changes for R36S runs natively on ARM64 Linux. The Windows game executable is never launched. Wine and Box86/64 are unnecessary.
- **Graphics and sound.** The BRender graphics code uses OpenGL ES 3 on the Mali-G31. SDL 3.4.16 handles the display through KMSDRM, audio through ALSA and the built-in controls. The R36S changes cover rendering, analog steering, physics and frame pacing.
- **Setup.** A Bash launcher and a Go helper prepare and verify your local files. The same import code powers the Windows and Linux tools. The icon comes from your own `carma2.exe`. Copying the game to the card and preparing it there both work offline.
- **Build.** Ubuntu 24.04 under WSL2, an AArch64 GCC cross-compiler, CMake and Ninja build the port. Python packages the downloads. See the [build guide](BUILD.md) to reproduce them.

## Compatibility and source

This is a community package for local installation, independent of the PortMaster catalogue. The r22 port was tested on one R36S with dArkOSen, ARM64, glibc 2.41, Mali-G31 and a GO-Super controller. The port requires glibc 2.38+, KMSDRM, EGL, OpenGL ES 3 and ALSA. Other handhelds and firmware builds may differ. Intro movies are skipped.

The repository contains installer code, packaging files and documentation. [Corresponding source code](https://github.com/brahma-te/Carmageddon-II-R36S-Setup/releases/download/v0.81-r22/C2-R36S-Source.zip) for the bundled engine and setup is available in the same release. See [BUILD.md](BUILD.md), [LICENSE](LICENSE) and [NOTICE.md](NOTICE.md). Thanks to the [Carpocalypse2](https://github.com/Link4Electronics/Carpocalypse2) contributors and original game developers.

**Share the setup link only.** Your prepared READY folder and your card contain commercial game files for personal use.

The R36S adaptation, installers and testing on my handheld were done in OpenAI Codex by **GPT-6.3 Astra**.
