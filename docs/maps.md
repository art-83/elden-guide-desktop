# Offline interactive maps

Open **Interactive map** in the wiki sidebar. Switch between Overland, Underground and Ashen Capital. Drag to pan, zoom with the wheel or buttons and select a marker to view its description and linked article. Nearby icons can overlap at low zoom.

The persistent upper-left filter panel groups markers under Locations, Equipment, Items and Characters. Expand a group to view its icon legend. Hover over a marker or focus it with the keyboard to preview its category, name, artwork, description and optional distance. Click the marker to read longer descriptions and open a linked article. Toggle a group or combine individual categories across groups. A partial check indicates a mixed selection. Only Sites of Grace are visible initially. Search includes all categories until you choose explicit filters. Zooming in progressively reveals nearby markers and preserves the selected point.

Select a saved character to center the map. Search filters the pins directly. Select a pin to see its details and approximate distance when a supported save position exists. Search uses source names and localized article titles where available. English source names remain searchable in Portuguese. The local Portuguese edition includes curated grace labels, article names and machine-assisted marker descriptions. These may differ from official localization.

The store loads each layer and projection frame once per open database. Consumers treat shared markers and transforms as read-only. A database replacement requires restarting the app. On `save.updated`, the map requests `wiki.map` with `progressOnly` enabled. The response updates the character roster, positions and known completion states while preserving the viewport, filters and search index. An unknown flag stays distinct from a pending objective.

Nearby lookup reads semantic candidates in one SQL statement. The store remembers up to 128 successful title matches by query, language, layer and result limit. Each request still computes distances from the current origin and checks the selected character's progress.

Article links open the local viewer. The importer records the order of original links by page ID and revision. When the rendered link count matches, a recognized map ID and marker ID select the corresponding point. Unknown maps or missing points show a notice. Generic links and mismatched article versions open the overview.

The viewer loads 1024, 2048, 4096 or 8192 pixel artwork according to viewport size, zoom and pixel density. Dragging moves the map plane at most once per animation frame. The viewer refreshes nearby pins when crossing a grid boundary.

## Import

The importer is one of the [edition tools](wiki-edition.md#local-tools), which are not in the repository. Close the app and run `make wiki-maps` after preparing the wiki database. This requires Node, TypeScript and Python. The importer reads the three pinned [Fextralife map](https://eldenring.wiki.fextralife.com/Interactive_Map) configurations as literal data. It caches them in `static/wiki/maps/` and stores the artwork in `static/wiki/assets/`. The runtime requires the assets and SQLite file only. Subsequent imports reuse the cache. A staged full setup rebuild includes the maps when the cache directory exists. Run the map target again after a standalone wiki dump.

The importer matches article links and unique normalized English titles. The composite key is the layer and marker ID. Article IDs can be shared across many locations or absent. They are independent of game item IDs and pickup flags.

## Position and distance

The offline `wiki.map` service reads the last available snapshot when loading a layer. A single character is selected automatically. With multiple characters, choose a slot even when a projection is unavailable. SaveWatcher events refresh progress and the last saved position without recentering the camera. No save data goes to Codex.

Map coordinates range from zero to one from the top left. For outdoor tiles `m60_XX_ZZ_00`, add the local X and Z coordinates to 256 times the respective tile indices. The overland projection fits independent linear transforms to 140 name matches against [ER Save Manager grace locations](https://github.com/Hapfel1/er-save-manager/blob/main/src/er_save_manager/data/locations.json). After excluding three outliers, the median residual was about 13 game units on the calibration set. This is not an independent accuracy estimate. The current database also projects supported underground and Ashen Capital areas through the conversion records described below. The wiki image alone supplies neither elevation nor pathfinding data.

The SQLite view exposes the estimated horizontal position. For example, find the closest linked stone of a specific tier with bound parameters for the article and projected player position.

```sql
SELECT marker_id, title, page_id,
       (estimated_world_x - :x) * (estimated_world_x - :x) +
       (estimated_world_z - :z) * (estimated_world_z - :z) AS distance_squared
FROM map_coordinates
WHERE layer = 'overland' AND page_id = :page_id
ORDER BY distance_squared, marker_id
LIMIT 1;
```

The viewer ranks results locally. Embeddings are unchanged. Voice and text chat do not yet invoke this lookup.

## Point progress

With the same tools, run `make wiki-points` to update `map_points` from the local map tables and the SaveForge catalog. The regular map import also runs this step. Restart the desktop after writing the database. SQLite holds shared map facts only. Character progress is evaluated in memory from the current read-only save snapshot.

The primary key for a wiki marker is `wiki:<layer>:<marker_id>`. The columns `world_x` and `world_z` on wiki records are surface estimates. Local game positions use `map_id`, `x`, `y` and `z`. Never compare local coordinates across different maps. Missing coordinates stay NULL. The optional local input directory `static/wiki/maps/positions/` accepts an authorized export containing `item_pickups.csv`, `locations.json`, `boss_locations.json` `boss_data.py` and `world_map_conversion.json` in the [ER Save Manager format](https://github.com/Hapfel1/er-save-manager/tree/299c9ec5f28f857a82cf6d74a2d8e9315bc28bcb/src/er_save_manager/data). The local import also reads optional `gather_nodes.json.gz`, `*Materials.csv`, `merchants.json` and `map_objects.json`. Keep the authorized inputs, revision and license local. The importer reads literal boss metadata without executing the file. Boss positions may represent an arena or tile center. Multiple items from one lot can share a flag. A reward flag indicates that the game awarded a lot, regardless of the current inventory.

Call `wiki.map_point` with an object such as `{"id":"wiki:overland:355","slot":0}`. The result reports coordinates, precision, event kind and nullable completion. An unknown flag, missing slot or unavailable save yields null. Activation, defeat and collection use distinct flags. Region IDs indicate that the game registered an area and cannot prove a visit to every location inside it. Unique normalized title matches are provisional. Ambiguous matches stay unlinked unless a more specific source resolves them.


## Map pixels and projection

Use `map_pixels` for map queries. It contains one row per projected record or unmatched marker, including distinct drops at shared locations. A paired wiki marker and game record appear together. Use `map_points` to audit both source rows or to include records without a placement. The extra positions are searchable in SQLite. The viewer keeps the three original wiki layers and their marker set.

| Fields | Meaning |
| --- | --- |
| `map_id, x, y, z` | Local game frame. Y is elevation. |
| `world_x, world_z` | Horizontal coordinates in the project's tile frame. |
| `projected_x, projected_y` | Calculated normalized location on the layer. |
| `display_x, display_y` | Original normalized wiki location when linked, otherwise the projection. |
| `pixel_x, pixel_y` | Display position multiplied by original layer dimensions, independent of zoom. |
| `wiki_marker_id, layer` | Composite key for joining the original marker, translation and article. |
| `point_id` | Stable lookup key for `wiki.map_point`. |

```sql
SELECT point_id, layer, wiki_marker_id, title, map_id, x, y, z,
       pixel_x, pixel_y, event_flag
FROM map_pixels
WHERE layer = 'overland' AND wiki_marker_id IN ('355', '1969');
```

The Python importer and Go player projection use the same layer frames from `map_frames` and nearest legacy anchors from `map_transforms`. The surface retains its previous calibration. Underground and Ashen Capital use independent median pairwise slopes and median offsets from matching grace names. Tile levels 0 through 2 are supported. Unresolved conversions, variant tiles such as suffix 10, DLC-only positions and off-image results do not produce a player pin. A compatible save location appears in `wiki.map` under `positions` with normalized X/Y and absolute pixelX/pixelY. The raw save is never written to SQLite.

Spatial links require the same layer, compatible event type, normalized name and a single candidate within 0.004 normalized distance for items, 0.009 for graces or 0.018 for bosses. Competing matches stay separate. These are heuristic associations. A marker may also have a unique SaveForge catalog flag independent of the spatial match. Node respawns, variable stock, ambiguous drops and flagless rewards cannot in general establish a permanent collection state. Missing flags resolve to unknown.

## Saved place names

A save stores a map ID and local coordinates, without a place name. The snapshot service uses a fixed table for large areas such as Stormveil Castle. For other maps it reads graces from `map_points` rows with `source='grace'`. A minor dungeon with one grace takes its name. Elsewhere the place is the nearest grace, as in `Near The First Step`, measured in a straight line. Open-world positions more than 500 units from any grace, and all positions without a wiki database, keep the region name. Portuguese names fall back to English when no translation is linked.

## Boss progress

Call `bosses.progress` with `{"slot":0}` to group encounters into `defeated`, `pending` and `unknown`. The slot can be omitted for a single character. The list comes from `map_points` rows with `source='boss'`, which hold one flag per encounter, including the DLC. Wiki markers only add Portuguese titles. The service fails if these rows were not imported. Results describe the last valid save in the current NG cycle, and `stale` reports a failed later read. The MCP tool `boss_progress` returns totals and lists one group on request.

## Nearby search

Run `make wiki-map-embed` after a standalone point import to update map vectors. The regular `make wiki-embed` and staged publication also build this index. The local encoder embeds distinct combinations of source name, item type, event kind, marker names, descriptions, category and linked article title. Long documents use overlapping token windows and a normalized mean. Identical inputs share a row in `map_embeddings`. The `map_documents` table links every point to its document. Embeddings exclude character state and coordinates.

Call `wiki.nearby` with `{"query":"Pedra de Forja [1]","language":"pt","slot":0}` for a direct lookup. The slot can be omitted for a single character. Proximity requests in `wiki.ask` and the voice evidence provider route here automatically. The chat answer is composed locally. Voice receives a short result with target position, direction and status through its normal evidence channel. No raw save, character name or player coordinates are sent.

Explicit names, upgrade tiers and supported categories take the direct SQL path. Descriptive queries use the multilingual map index and check matching terms in the document and article summary. A failed semantic match can return no result. SQL ranks points on the current layer by straight-line distance in original map pixels. The service checks each event against the current snapshot, skips completed and unknown points and discloses any closer unknown candidates. Results cannot establish a walkable route or guarantee accessibility. A missing save, unsupported position or ambiguous slot produces a status instead of a guessed origin.
