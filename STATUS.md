# Setup 1 verification

- **Windows x86-64.** The extracted EXE completed a local import from the installed GOG folder. The Windows folder selector and completion dialog were exercised. The application is unsigned.
- **Linux x86-64.** The GTK 3 folder chooser and success dialog ran on a virtual display in Ubuntu 24.04 under WSL2. The helper produced a second READY directory without changing a test save in the first one.
- **PortMaster.** The official [PortMaster-GUI installer](https://github.com/PortsMaster/PortMaster-GUI/tree/02eec16e498b46174ca80c0f723ca8db081c2350) accepted the archive in a test ArkOS folder. The offline installer added the game and local artwork path while preserving the previous menu entry.
- **Handheld import.** The ARM64 helper ran under QEMU. Missing input produced an error. A valid nested copy installed successfully. Existing gamedata was preserved. An input without music or a launcher icon was covered by a unit test.
- **Cross-check.** All three paths produced the same 2,112 game files, including seven music tracks, on one local installation. The 32×32 icon matched all 1,024 pixels of the icon extracted by Windows. File counts can differ between installations.
- **First and second launch.** The same launcher was tested in an isolated Linux folder with the ARM64 helper under QEMU and a native x86-64 diagnostic game build. It reached a race, ran for 25 seconds, returned to the menu and started again with the input removed. The second run left the setup log intact.
- **Real hardware.** The bundled r19 engine matches the previously tested R36S executable, SHA-256 `4af8840b354d0cc3b682ee12d71de23d8f384d9d54c15e7f53e131359fa44de7`. In earlier powered runs on one R36S, Timber 1 and City averaged 56.11 and 58.94 FPS. Individual frame stalls can occur. No performance claim is made for other devices.

## Fresh installs on a physical R36S

On 16 December 2026, the release copy of `c2r36s.zip` was extracted on an existing exFAT games card in one R36S with dArkOSen. The previous port had been removed from Ports and backed up. Each run started with its own empty installation and an installed GOG folder in `c2r36s/data`.

The timer ran on the handheld from invoking the unmodified launcher to the engine’s first main-menu log entry. Copying the GOG folder, extracting the ZIP and restoring the previous profile were outside the measurement. Times in each column are cumulative.

| Clean launch | Import complete | Engine started | Main menu |
| --- | ---: | ---: | ---: |
| 1 | 38.9 s | 42.7 s | 48.0 s |
| 2 | 35.2 s | 39.4 s | 44.3 s |

After the first menu appeared, the test harness could not find a process listing on this firmware. The previous install was restored automatically. The second test used a corrected exit check and the same release ZIP. Both launches reached the main menu with Mali-G31, ALSA and the GO-Super controller.

The test operator restored the previous profile separately. All 12 profile files matched the backup after relaunch, including both saves and the custom key mapping. The next launch skipped import and left the setup log unchanged. The launcher produced both icon sizes from the local EXE. The original favourite and play history were migrated separately. The installer does not edit the global games list or restore old saves.

The script was launched directly on the handheld with EmulationStation temporarily stopped. The frontend resumed afterwards. Selecting the new entry by hand, checking its appearance in each theme and rebooting were outside this test. This local package has not been submitted to the official PortMaster catalogue.
