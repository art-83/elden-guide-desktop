#ifndef BEACON_CORE_H
#define BEACON_CORE_H

#include <stddef.h>
#include <stdint.h>

#define BEACON_SLOTS 10
#define BEACON_FUNCTIONS 6

struct beacon_record {
    int32_t id;
    float x, y;
    uint8_t layer, icon;
    uint16_t flags;
};

enum beacon_result {
    BEACON_OK,
    BEACON_UNSUPPORTED_GAME,
    BEACON_NOT_LOADED,
    BEACON_INCONSISTENT,
    BEACON_FULL,
    BEACON_DUPLICATE,
    BEACON_INVALID_POSITION,
    BEACON_UNVERIFIED,
    BEACON_NOT_FOUND
};

struct beacon_function {
    uint32_t rva;
    uint32_t size;
    uint64_t hash;
};

struct beacon_env {
    uint64_t base;
    const struct beacon_function *functions;
    size_t function_count;
    /* Returns zero when the whole range cannot be read. */
    int (*read)(uint64_t address, void *out, size_t size);
    void (*place)(uint64_t function, uint64_t view, uint32_t layer, const float *xy);
    void (*remove)(uint64_t function, uint64_t view, uint64_t item);
};

struct beacon_state {
    uint64_t view;
    uint64_t list;
    uint64_t records;
    uint64_t used;
    uint32_t last_id;
    uint32_t limit;
};

extern const struct beacon_function beacon_functions[BEACON_FUNCTIONS];

uint64_t beacon_hash(uint64_t hash, const uint8_t *data, size_t size);
enum beacon_result beacon_check(const struct beacon_env *env, struct beacon_state *state);
enum beacon_result beacon_add(const struct beacon_env *env, uint32_t layer, float x, float y,
                              uint32_t *id);
/* Writes slot indexes in creation order. */
enum beacon_result beacon_list(const struct beacon_env *env, struct beacon_state *state,
                               struct beacon_record *records, int32_t *order);
/* The map must be closed: its menu keeps a pointer to the selected item. */
enum beacon_result beacon_remove(const struct beacon_env *env, uint32_t id);
const char *beacon_message(enum beacon_result result);

#endif
