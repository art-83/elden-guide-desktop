---
name: beacons
description: Inspect and manage beacons in the running launcher session.
---

## list_beacons

Read live beacons before resolving an existing target. Internal IDs, slots and display numbers can differ. Clarify ambiguous targets.

## write_beacon

Only on explicit request, mark the destination the player agreed to. For an indoor item, always mark the entrance to the containing location, even when the player asks to mark the item itself. This applies to caves, catacombs, mines, buildings and other interiors. Tell the player the beacon marks the entrance. Search world_points by the landmark name and pass only location with its exact title. For example, to reach the Uchigatana in Deathtouched Catacombs use location="Deathtouched Catacombs". Never substitute a pickup, interior projection, grace or offset for the entrance. If the entrance is ambiguous or unavailable, leave the map unchanged and explain why. Never fall back to the item's coordinates.

For outdoor targets, use marker_id for verified overland markers and pixel_x with pixel_y only for explicit map pixel requests. Check the map layer. Never guess, replace an existing beacon or queue a change. Report success only after confirmation from the tool. If full, ask which beacon the player wants removed.

## remove_beacon

Only on explicit request, look up the current internal ID first. Require the player's explicit confirmation that the in-game map is closed before setting map_closed=true. Never infer this from an image. Never queue removal. Confirm only from a successful result.
