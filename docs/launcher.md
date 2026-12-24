# Game launcher

The button in the lower right corner opens Elden Ring through [me3](https://github.com/garyttierney/me3) with the [beacon library](../src/native/beacon_mod/README.md). **Initial setup** in the sidebar downloads the pinned me3 release from GitHub, checks its SHA-256 digest and copies the program files and licenses to `build/me3/`. You can also extract the release there yourself. An existing me3 is never replaced. Run `make beacon-mod` before building the desktop to embed the library. The button is hidden when either is missing.

The app looks for the game in the Steam libraries on Linux and Windows. If it finds nothing, the button and **Initial setup** ask for the game folder. The app stores the choice in `elden-guide/launcher.json` under the user configuration directory.

Each launch copies the library to a private session directory under the user cache and creates a me3 profile with online play disabled. The app never writes to the game directory. The status reports active beacons only after the library is mapped in the game process. A separate process of the same executable waits for the game to close, removes the session and keeps the last `beacon.log`. It does so even if the app closes first. If that process is interrupted, the next start removes sessions older than five minutes while no game is running.

The launcher polls every 500 ms, or every 250 ms during startup and shutdown. While the game runs, the button keeps its original size. Hover or focus it to see Stop game. This sends a normal window close request through the loaded library after checking for an active character. After two seconds, the launcher forcibly terminates the Elden Ring process that still has the exact session library mapped and checks for exit. Unsaved progress may be lost. The open_game and close_game MCP tools use this same launcher and take no arguments. Games opened outside the launcher cannot be stopped here.

The profile uses the separate save `BeaconTest.sl2`. Progress made there does not reach `ER0000.sl2`. The profile, the map and Melina follow whichever of the two files was written last. Opening the game from Steam skips me3 and the library, and starts Easy Anti-Cheat as usual.

## Beacon requests

The MCP process and the library exchange small binary files inside the private session directory. The library claims a request by renaming it and rejects expired ones. The sender withdraws a request that was not claimed in six seconds, so nothing runs later.

The game stores an increasing ID, a reusable slot and the creation order of each beacon. The number shown on the map is not the ID. The tools return slot and order until the relation is confirmed in the game.

The [map unit reference](https://elden-ring-save-manager.readthedocs.io/en/main/technical/save-format/elden-ring/) uses global tile coordinates with a 128-unit center offset. Our projection omits that offset. This gives `x = worldX - 7040` and `y = 16512 - worldZ`. Wiki image markers remain approximate. For dungeon entrances, use `write_beacon` with the exact English or Portuguese `location` alone. This requires one overland Locations marker and excludes interior pickups and graces.

## Verification

Launching and loading were verified on Linux. The Windows code is only cross-compiled. Reading, placing by coordinates and removing were tested with synthetic memory and in an isolated Wine process, not yet in the game.

## Rules

- Never create, change or remove files in the game directory. The game and Steam may still update their own caches there.
- Never edit a save file. Changes reach a save only through the game's own autosave.
- Ask for a beacon only while the game is open with the library loaded and a character active. Refuse the request otherwise and do not queue it for later.

## Visual context

Ask Melina what is visible in the game to request a single frame. Other MCP clients can call `game_screenshot` with an empty object. The response contains a JPEG with a maximum long edge of 1600 pixels. The app keeps the frame in memory only. External clients control their own retention.

The game window must be available through X11 or XWayland with a compositor on Linux, or support PrintWindow on Windows. Minimized windows, exclusive fullscreen and some GPU renderers may prevent capture. Try borderless windowed mode. The tool refuses unavailable or black frames and never falls back to a desktop capture.
