#include "core.h"

#define PLACE_RVA 0x8878f0
#define REMOVE_RVA 0x887eb0
#define GAME_DATA_RVA 0x3d64fb8
#define MENU_RVA 0x3d72840
#define LIMIT_RVA 0x3b3e8a0
#define SAVE_VTABLE_RVA 0x2ac7348
#define VIEW_VTABLE_RVA 0x2add450
#define ITEMS_VTABLE_RVA 0x2adaf60
#define SAVE_FIELD 0x68
#define RECORDS_OFFSET 0x118
#define LIST_OFFSET 0xff8
#define SLOTS BEACON_SLOTS
#define ORDER_PER_BLOCK 4

/* Fingerprints avoid calling into any other game version. */
const struct beacon_function beacon_functions[BEACON_FUNCTIONS] = {
    {PLACE_RVA, 108, 0xc03404891aaccb95},
    {0x87a850, 269, 0xfbcaa579a29c8571},
    {0x81a200, 165, 0x58b1bb8d83fc9919},
    {REMOVE_RVA, 123, 0x4b4933670233e5a4},
    {0x87a960, 254, 0x4db2c93a25438bd6},
    {0x81a420, 239, 0xbd83e374d32023d3},
};

uint64_t beacon_hash(uint64_t hash, const uint8_t *data, size_t size) {
    for (size_t i = 0; i < size; i++) hash = (hash ^ data[i]) * 0x100000001b3;
    return hash;
}

static int supported(const struct beacon_env *env) {
    for (size_t i = 0; i < env->function_count; i++) {
        const struct beacon_function *f = &env->functions[i];
        uint64_t hash = 0xcbf29ce484222325;
        uint8_t chunk[64];
        for (uint32_t done = 0; done < f->size;) {
            uint32_t size = f->size - done < sizeof chunk ? f->size - done : sizeof chunk;
            if (!env->read(env->base + f->rva + done, chunk, size)) return 0;
            hash = beacon_hash(hash, chunk, size);
            done += size;
        }
        if (hash != f->hash) return 0;
    }
    return 1;
}

static int read64(const struct beacon_env *env, uint64_t address, uint64_t *value) {
    return env->read(address, value, sizeof *value);
}

static int follow(const struct beacon_env *env, uint64_t address, uint64_t *value) {
    return read64(env, address, value) && *value >= 0x10000 && !(*value & 7);
}

enum beacon_result beacon_check(const struct beacon_env *env, struct beacon_state *state) {
    uint64_t game, save, menu, popup, vtable, items_list, items, capacity;
    if (!supported(env)) return BEACON_UNSUPPORTED_GAME;
    if (!follow(env, env->base + GAME_DATA_RVA, &game) || !follow(env, game + SAVE_FIELD, &save) ||
        !follow(env, env->base + MENU_RVA, &menu) || !follow(env, menu + 0x80, &popup) ||
        !follow(env, popup + 0x250, &state->view))
        return BEACON_NOT_LOADED;
    state->list = save + LIST_OFFSET;
    if (!read64(env, save, &vtable) || vtable != env->base + SAVE_VTABLE_RVA ||
        !read64(env, state->view, &vtable) || vtable != env->base + VIEW_VTABLE_RVA ||
        !read64(env, state->view + 0x300, &vtable) || vtable != env->base + ITEMS_VTABLE_RVA ||
        !read64(env, state->view + 0x338, &items_list) || items_list != state->list ||
        !read64(env, state->view + 0x330, &items) ||
        !read64(env, state->list + 0x8, &state->records) || state->records != save + RECORDS_OFFSET ||
        !read64(env, state->list + 0x10, &capacity) || capacity != SLOTS ||
        !read64(env, state->list + 0x40, &state->used) || state->used != items ||
        !env->read(state->list + 0x48, &state->last_id, 4) ||
        !env->read(env->base + LIMIT_RVA, &state->limit, 4) || state->limit > SLOTS)
        return BEACON_INCONSISTENT;
    return BEACON_OK;
}

static int read_records(const struct beacon_env *env, const struct beacon_state *state,
                        struct beacon_record *records) {
    return env->read(state->records, records, SLOTS * sizeof *records);
}

static uint64_t active(const struct beacon_record *records) {
    uint64_t count = 0;
    for (int i = 0; i < SLOTS; i++) count += records[i].id >= 0;
    return count;
}

enum beacon_result beacon_list(const struct beacon_env *env, struct beacon_state *state,
                               struct beacon_record *records, int32_t *order) {
    uint64_t blocks, count, first, block;
    uint32_t seen = 0;
    enum beacon_result result = beacon_check(env, state);
    for (int i = 0; i < SLOTS; i++) order[i] = -1;
    if (result != BEACON_OK) return result;
    if (state->used > SLOTS || !read_records(env, state, records) || active(records) != state->used)
        return BEACON_INCONSISTENT;
    if (!state->used) return BEACON_OK;
    /* The order is a double-ended queue of slot indexes split into small blocks. */
    if (!follow(env, state->list + 0x28, &blocks) || !read64(env, state->list + 0x30, &count) ||
        !read64(env, state->list + 0x38, &first) || !count || count > 1024 || count & (count - 1))
        return BEACON_INCONSISTENT;
    for (uint64_t i = 0; i < state->used; i++) {
        uint64_t at = first + i;
        int32_t slot;
        if (!follow(env, blocks + (at / ORDER_PER_BLOCK & (count - 1)) * 8, &block) ||
            !env->read(block + at % ORDER_PER_BLOCK * 4, &slot, 4) || slot < 0 || slot >= SLOTS ||
            seen & 1u << slot || records[slot].id < 0)
            return BEACON_INCONSISTENT;
        seen |= 1u << slot;
        order[i] = slot;
    }
    return BEACON_OK;
}

enum beacon_result beacon_add(const struct beacon_env *env, uint32_t layer, float x, float y,
                              uint32_t *id) {
    struct beacon_state before, after;
    struct beacon_record records[SLOTS];
    enum beacon_result result;
    /* Negated comparisons also reject NaN. */
    if (layer > 255 || !(x > 0 && x < 20000) || !(y > 0 && y < 20000))
        return BEACON_INVALID_POSITION;
    if ((result = beacon_check(env, &before)) != BEACON_OK) return result;
    if (!read_records(env, &before, records) || active(records) != before.used)
        return BEACON_INCONSISTENT;
    /* The game drops an existing beacon when the limit is reached. */
    if (before.used >= before.limit) return BEACON_FULL;
    for (int i = 0; i < SLOTS; i++)
        if (records[i].id >= 0 && records[i].layer == layer && records[i].x == x &&
            records[i].y == y)
            return BEACON_DUPLICATE;

    const float xy[2] = {x, y};
    env->place(env->base + PLACE_RVA, before.view, layer, xy);

    if (beacon_check(env, &after) != BEACON_OK || after.used != before.used + 1 ||
        after.last_id != before.last_id + 1 || !read_records(env, &after, records))
        return BEACON_UNVERIFIED;
    for (int i = 0; i < SLOTS; i++)
        if (records[i].id == (int32_t)after.last_id && records[i].x == x && records[i].y == y &&
            records[i].layer == layer) {
            *id = after.last_id;
            return BEACON_OK;
        }
    return BEACON_UNVERIFIED;
}

static uint64_t find_item(const struct beacon_env *env, const struct beacon_state *state,
                          int32_t slot) {
    uint64_t items, count, first, item, records;
    int32_t index;
    if (!follow(env, state->view + 0x318, &items) || !read64(env, state->view + 0x320, &count) ||
        !read64(env, state->view + 0x328, &first) || !count || count > 1024 || count & (count - 1))
        return 0;
    for (uint64_t i = 0; i < state->used; i++) {
        if (!follow(env, items + (first + i & (count - 1)) * 8, &item) ||
            !read64(env, item + 0x10, &records) || records != state->records ||
            !env->read(item + 0x18, &index, 4))
            return 0;
        if (index == slot) return item;
    }
    return 0;
}

enum beacon_result beacon_remove(const struct beacon_env *env, uint32_t id) {
    struct beacon_state before, after;
    struct beacon_record old[SLOTS], now[SLOTS];
    int32_t order[SLOTS], slot = -1;
    enum beacon_result result = beacon_list(env, &before, old, order);
    if (result != BEACON_OK) return result;
    for (int i = 0; i < SLOTS; i++)
        if (old[i].id >= 0 && (uint32_t)old[i].id == id) slot = i;
    if (slot < 0) return BEACON_NOT_FOUND;
    uint64_t item = find_item(env, &before, slot);
    if (!item) return BEACON_INCONSISTENT;
    env->remove(env->base + REMOVE_RVA, before.view, item);

    if (beacon_list(env, &after, now, order) != BEACON_OK || after.used != before.used - 1 ||
        now[slot].id >= 0)
        return BEACON_UNVERIFIED;
    for (int i = 0; i < SLOTS; i++)
        if (i != slot && (now[i].id != old[i].id || now[i].x != old[i].x || now[i].y != old[i].y))
            return BEACON_UNVERIFIED;
    return BEACON_OK;
}

const char *beacon_message(enum beacon_result result) {
    switch (result) {
    case BEACON_OK: return "OK";
    case BEACON_UNSUPPORTED_GAME: return "Unsupported game version. Nothing was called";
    case BEACON_NOT_LOADED: return "Map data is not loaded. Load a character first";
    case BEACON_INCONSISTENT: return "Unexpected beacon data. Nothing was called";
    case BEACON_FULL: return "Beacon limit reached. Remove one on the map first";
    case BEACON_DUPLICATE: return "A beacon already exists at this position";
    case BEACON_INVALID_POSITION: return "Invalid position";
    case BEACON_UNVERIFIED: return "The game was called but the result could not be verified";
    case BEACON_NOT_FOUND: return "No beacon has this ID";
    }
    return "Unknown result";
}
