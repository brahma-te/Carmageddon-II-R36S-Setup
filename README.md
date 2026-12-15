# Carmageddon II on R36S

**[Download for Windows](https://github.com/brahma-te/Carmageddon-II-R36S-Setup/releases/download/v0.81-r19-setup.1/C2-R36S-Windows.zip)** · **[Download for Linux](https://github.com/brahma-te/Carmageddon-II-R36S-Setup/releases/download/v0.81-r19-setup.1/C2-R36S-Linux.tar.gz)** · **[PortMaster ZIP](https://github.com/brahma-te/Carmageddon-II-R36S-Setup/releases/download/v0.81-r19-setup.1/c2r36s.zip)**

[Українська інструкція](README.uk.md) · [Source and build tools](https://github.com/brahma-te/Carmageddon-II-R36S-Setup/releases/download/v0.81-r19-setup.1/C2-R36S-Source.zip) · [SHA-256](https://github.com/brahma-te/Carmageddon-II-R36S-Setup/releases/download/v0.81-r19-setup.1/SHA256SUMS.txt)

Unofficial offline setup for **R36S with dArkOSen**. Bring your own installed [GOG copy of Carmageddon II](https://www.gog.com/en/game/carmageddon_2_carpocalypse_now). Choose **one** method below. Each download includes the open-source ARM64 engine. No command line, Python or internet connection is needed to prepare the game.

**Install the GOG game on a PC first.** Use the folder containing `DATA` and `DATA.TWT`. Keep `carma2.exe` there for the original menu icon and `MUSIC` for the soundtrack. The GOG installer alone will not work. The Windows game is never run by this tool.

## Windows or Linux

1. Extract the entire setup archive into a writable folder on your PC. Open **Prepare R36S**.
2. Choose the installed game folder. You can also put the whole game folder inside **GOG** before starting the tool.
3. When it finishes, copy **both items** in **READY → ports** into the **ports** folder on your games card. If a folder named `c2r36s` is already there, back it up first.
4. Safely eject the card. Insert it into the powered-off R36S and start **Ports → Carmageddon II - R36S**.

Use a 64-bit Windows PC or a 64-bit x86 Linux desktop with GTK 3. On Linux, extract to your home folder and allow the file to run in Properties → Permissions if needed. Allow about 400 MB of free space on the PC and the card. A repeat run creates **READY 2**, **READY 3**, and so on. The setup never writes to your original installation or picks a card for you.

## PortMaster or manual setup on the handheld

1. Extract **c2r36s.zip** directly into the active **ports** folder. On the tested R36S that is `/roms/ports`. Alternatively, place the unopened ZIP in `ports/autoinstall` and start PortMaster once. [Offline installation guide](https://portmaster.games/installation/installing-ports/).
2. Put the **installed GOG game folder** inside **ports → c2r36s → data**. Leave about 400 MB free **after** copying it.
3. Refresh the games list or restart the console. Launch **Ports → Carmageddon II - R36S**. The first launch prepares and checks your files, then starts the game. Use the same menu entry every time.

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

The icon is read locally from the installed GOG launcher if it has the supported 32×32 icon. Its display depends on your frontend and theme. The launcher leaves global gamelist.xml untouched. No screenshot, original icon, game data or music is included in these downloads.

## Compatibility and source

This is a community package for local installation, independent of the PortMaster catalogue. The r19 game engine has been tested on one R36S with dArkOSen, ARM64, glibc 2.41, Mali-G31 and a GO-Super controller. The port requires glibc 2.38+, KMSDRM, EGL, OpenGL ES 3 and ALSA. Other handhelds and firmware builds may differ. Intro movies are skipped. See [test results and limitations](STATUS.md).

The repository contains installer code, packaging files and documentation. [Corresponding source code](https://github.com/brahma-te/Carmageddon-II-R36S-Setup/releases/download/v0.81-r19-setup.1/C2-R36S-Source.zip) for the bundled engine and setup is available in the same release. See [BUILD.md](BUILD.md), [LICENSE](LICENSE) and [NOTICE.md](NOTICE.md). Thanks to the [Carpocalypse2](https://github.com/Link4Electronics/Carpocalypse2) contributors and original game developers.

**Share the setup link only.** Your prepared READY folder and your card contain commercial game files for personal use.
