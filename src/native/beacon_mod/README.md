# Beacon library

A small C library that asks Elden Ring to read, add or remove map beacons through its own code. It runs inside the game process, so it has no runtime or dependency. The Go executable embeds it and the [launcher](../../../docs/launcher.md) loads it for one session. Use it only offline and without Easy Anti-Cheat.

Run `make beacon-mod` to write `src/core/launcher/embedded/elden_guide_beacon.dll`. The build needs clang, lld-link and the Wine headers and import libraries. It downloads nothing.

## Behavior

The library polls its own directory for a `request` file. Each request runs on the main thread while the game collects window messages. Results go to a `response` file and to `elden_guide_beacon.log`.

Before calling the game, the library checks:

- Fingerprints of the six known functions. Another game version is refused.
- The pointers, tables and counters of the map view and beacon list.
- When adding, a free beacon slot and no beacon at the same position. The game drops the oldest beacon beyond its limit of five.
- When removing, that the ID exists and its map item refers to the same slot. The map must be closed, because its menu keeps a pointer to the selected item. The library cannot detect an open map.
- The me3 mod host is loaded. Easy Anti-Cheat can be invisible in the module list under Proton, so the library refuses sessions that me3 did not start.

Afterwards it verifies the changed and remaining records. These checks reduce the risk of a crash but cannot rule it out. It cannot tell whether the session is offline. Back up the save first.

## Observed layout

Found on December 23, 2026 with a local memory tracing script and by reading the executable. Addresses are relative to the executable image and apply only to the fingerprinted version. Names are descriptive, not official.

| Location | Meaning |
| --- | --- |
| `0x8878f0` | Enforces the limit, then places a beacon (view, layer, XY pointer) |
| `0x87a850` | Creates the record and its map item |
| `0x81a200` | Assigns the next ID and stores the record |
| `0x887eb0` | Removes a beacon (view, map item) |
| `0x87aa60` | Removes the oldest beacon |
| `[0x3d64fb8]+0x68` | Save data. Records start at `+0x118`, the list object at `+0xff8`, with the creation order at `+0x18` |
| `[[0x3d72840]+0x80]+0x250` | Map view. Its beacon items start at `+0x300` |
| `0x3b3e8a0` | Beacon limit |

The Go tests in `tests/backend/beacon_mod/unit` use synthetic memory and an isolated Wine prefix. They skip when the tools are missing.
