---
name: characters
description: Consult saved characters, equipment, progress and map locations.
---

## list_characters

Other reads need no slot when the save has a single character, so never start with this call. Use it when the player names a character or a read reports an ambiguous slot. Resolve saved slots by name and level. If multiple characters match, ask which one. Never guess the active slot.

## character_state

Read the requested slot's level, attributes, runes, NG cycle and last saved location. Set equipment=true for equipment questions. For build advice, read the current attributes and equipment first, then look up only missing weapon requirements or scaling in the wiki. Mention stale data. Missing equipment data does not imply an empty slot.

## world_points

Search a short item or landmark name across layers with nearby=false. Use nearby=true for distances from the last saved position on the same map layer. Omit name for an overview. Use the selected slot. Distances are straight-line pixels on the original map, not walking distances. Interpret completed with the event type. Null means unknown. Distinguish an item from a boss or grace with the same name.

For the nearest unbeaten boss, filter nearby bosses by confirmed progress before comparing distances. Unknown progress is inconclusive. Proximity alone cannot establish the next story boss. Resolve follow-ups like “can it bleed?” against the last confirmed boss and look up that name with the combat question.

For an indoor item, look up the containing location by name and verify its overland entrance in the Locations category. Use the entrance for directions and distance. Never use projected interior pixels for surface navigation.

## boss_progress

Use this read for how many or which bosses were defeated or remain. Omit status for totals. Set status to defeated, pending or unknown to list one group. Pass the selected slot. Totals include DLC encounters, marked with dlc=true, and do not prove ownership. Unknown bosses are neither defeated nor pending. The result describes the last save in the current NG cycle, not earlier journeys. Mention stale data. Summarize long lists aloud instead of reading every name.

## inventory_items

Use this read for whether the player owns an item, how many, or what they carry. Set name to the main words of the item, in English or Portuguese. Set category to list one group. Omit both for the number of different items per category. An empty list for a Portuguese name can mean a missing translation, so retry with the English name before saying the player lacks it. Place tells carried items, key items and the storage chest apart. Compare upgrade materials with wiki requirements only after reading the owned quantities. The result describes the last save, so items used since then may still appear. Mention stale data. Summarize long lists aloud.

## world_state

Use this single read for questions about revealed maps, unlocked areas, or an overview of saved world progress. Pass the selected slot. Ask which character only if ambiguous. Reuse the returned location and NG cycle. Report stale data. Visible maps describe map textures, not full exploration or access. Unlocked regions are saved area records, not completion. The region count includes unnamed records. Null counts are unavailable. If unknownMaps is nonempty, give only confirmed totals and mention incomplete coverage. DLC entries do not prove ownership. Never infer boss defeats or cleared dungeons from these lists.

Use world_state for time of day and night encounters. savedWorldTime is the in-game clock at the last save. Never substitute updatedAt, system time or play duration. Treat estimatedPeriod as approximate and transition as uncertain. If the clock is missing, report that it is unknown. Verify encounter conditions separately in the wiki. Never promise a spawn based on time alone.
