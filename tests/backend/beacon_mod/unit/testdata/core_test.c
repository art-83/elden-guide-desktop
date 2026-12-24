#include <math.h>
#include <stdio.h>
#include <string.h>

#include "core.h"

static uint8_t image[0x3d73000];
static uint8_t game[0x100], save[0x3000], menu[0x100], popup[0x300], view[0x400];
static uint64_t order_map[2];
static int32_t order_blocks[2][4];
static uint64_t item_map[8];
static uint8_t items[10][0x20];
static struct beacon_function functions[1] = {{0x8878f0, 100, 0}};
static int calls, broken, failures;

static uint64_t at(void *p) { return (uint64_t)p; }
static void put(void *p, uint64_t v) { memcpy(p, &v, 8); }

static int inside(uint64_t a, size_t n, void *p, size_t size) {
    return a >= at(p) && a + n <= at(p) + size;
}

static int fake_read(uint64_t a, void *out, size_t n) {
    if (!inside(a, n, image, sizeof image) && !inside(a, n, game, sizeof game) &&
        !inside(a, n, save, sizeof save) && !inside(a, n, menu, sizeof menu) &&
        !inside(a, n, popup, sizeof popup) &&
        !inside(a, n, item_map, sizeof item_map) && !inside(a, n, items, sizeof items) &&
        !inside(a, n, order_map, sizeof order_map) &&
        !inside(a, n, order_blocks, sizeof order_blocks) && !inside(a, n, view, sizeof view))
        return 0;
    memcpy(out, (void *)a, n);
    return 1;
}

static void set_record(int slot, int32_t id, float x, float y) {
    uint8_t *r = save + 0x118 + slot * 16;
    memset(r, 0, 16);
    memcpy(r, &id, 4);
    memcpy(r + 4, &x, 4);
    memcpy(r + 8, &y, 4);
    r[13] = 1;
}

static void fake_place(uint64_t function, uint64_t v, uint32_t layer, const float *xy) {
    uint64_t used;
    uint32_t id;
    calls++;
    if (function != at(image) + 0x8878f0 || v != at(view) || layer != 0) failures++;
    if (broken) return;
    memcpy(&used, save + 0xff8 + 0x40, 8);
    memcpy(&id, save + 0xff8 + 0x48, 4);
    id++;
    set_record((int)used, (int32_t)id, xy[0], xy[1]);
    memcpy(save + 0xff8 + 0x48, &id, 4);
    put(save + 0xff8 + 0x40, used + 1);
    put(view + 0x330, used + 1);
}

static void fake_remove(uint64_t function, uint64_t v, uint64_t item) {
    int32_t slot;
    int position = 0, used = view[0x330];
    calls++;
    memcpy(&slot, (uint8_t *)item + 0x18, 4);
    if (function != at(image) + 0x887eb0 || v != at(view)) failures++;
    if (broken) return;
    set_record(slot, -1, 0, 0);
    while (order_blocks[(7 + position) / 4 % 2][(7 + position) % 4] != slot) position++;
    for (; position < used - 1; position++)
        order_blocks[(7 + position) / 4 % 2][(7 + position) % 4] =
            order_blocks[(8 + position) / 4 % 2][(8 + position) % 4];
    put(save + 0xff8 + 0x40, (uint64_t)used - 1);
    put(view + 0x330, (uint64_t)used - 1);
}

static struct beacon_env setup(int used) {
    uint32_t limit = 5, last = 8;
    memset(game, 0, sizeof game);
    memset(save, 0, sizeof save);
    memset(image + 0x8878f0, 0x90, 100);
    functions[0].hash = beacon_hash(0xcbf29ce484222325, image + 0x8878f0, 100);
    put(image + 0x3d64fb8, at(game));
    put(game + 0x68, at(save));
    put(image + 0x3d72840, at(menu));
    put(menu + 0x80, at(popup));
    put(popup + 0x250, at(view));
    put(save, at(image) + 0x2ac7348);
    put(view, at(image) + 0x2add450);
    put(view + 0x300, at(image) + 0x2adaf60);
    put(view + 0x330, (uint64_t)used);
    put(view + 0x338, at(save) + 0xff8);
    put(save + 0xff8 + 0x8, at(save) + 0x118);
    put(save + 0xff8 + 0x10, 10);
    put(save + 0xff8 + 0x40, (uint64_t)used);
    memcpy(save + 0xff8 + 0x48, &last, 4);
    memcpy(image + 0x3b3e8a0, &limit, 4);
    for (int i = 0; i < 10; i++)
        set_record(i, i < used ? i + 1 : -1, i < used ? 100.0f + i : 0, i < used ? 200 : 0);
    calls = broken = 0;
    return (struct beacon_env){at(image), functions, 1, fake_read, fake_place, fake_remove};
}

static void expect(const char *name, struct beacon_env env, float x, float y,
                   enum beacon_result wanted, int wanted_calls) {
    uint32_t id = 0;
    enum beacon_result got = beacon_add(&env, 0, x, y, &id);
    if (got != wanted || calls != wanted_calls || (got == BEACON_OK && id != 9)) {
        printf("FAIL %s: %s calls=%d id=%u\n", name, beacon_message(got), calls, id);
        failures++;
    }
}

/* The queue starts at the last entry of the second block and wraps around. */
static struct beacon_env setup_order(const int32_t *slots, int used) {
    struct beacon_env env = setup(used);
    order_map[0] = at(order_blocks[0]);
    order_map[1] = at(order_blocks[1]);
    put(save + 0xff8 + 0x28, at(order_map));
    put(save + 0xff8 + 0x30, 2);
    put(save + 0xff8 + 0x38, 7);
    for (int i = 0; i < used; i++) order_blocks[(7 + i) / 4 % 2][(7 + i) % 4] = slots[i];
    put(view + 0x318, at(item_map));
    put(view + 0x320, 8);
    put(view + 0x328, 6);
    for (int i = 0; i < used; i++) {
        item_map[(6 + i) % 8] = at(items[i]);
        put(items[i] + 0x10, at(save) + 0x118);
        memcpy(items[i] + 0x18, &slots[i], 4);
    }
    return env;
}

static void expect_order(const char *name, struct beacon_env env, const int32_t *slots, int used,
                         enum beacon_result wanted) {
    struct beacon_state state;
    struct beacon_record records[BEACON_SLOTS];
    int32_t order[BEACON_SLOTS];
    enum beacon_result got = beacon_list(&env, &state, records, order);
    int wrong = got != wanted || calls;
    for (int i = 0; got == BEACON_OK && i < BEACON_SLOTS; i++)
        wrong |= order[i] != (i < used ? slots[i] : -1);
    if (wrong) {
        printf("FAIL %s: %s\n", name, beacon_message(got));
        failures++;
    }
}

static void expect_remove(const char *name, struct beacon_env env, uint32_t id,
                          enum beacon_result wanted, int wanted_calls) {
    enum beacon_result got = beacon_remove(&env, id);
    if (got != wanted || calls != wanted_calls) {
        printf("FAIL %s: %s calls=%d\n", name, beacon_message(got), calls);
        failures++;
    }
}

int main(void) {
    struct beacon_env env;
    expect("adds", setup(4), 3616.939f, 6549, BEACON_OK, 1);
    expect("adds to an empty list", setup(0), 3616.939f, 6549, BEACON_OK, 1);
    expect("full", setup(5), 3616.939f, 6549, BEACON_FULL, 0);
    expect("duplicate", setup(4), 101, 200, BEACON_DUPLICATE, 0);
    expect("not finite", setup(4), NAN, 1, BEACON_INVALID_POSITION, 0);
    expect("out of range", setup(4), 1, 20000, BEACON_INVALID_POSITION, 0);

    env = setup(4);
    image[0x8878f0 + 99] ^= 1;
    expect("other version", env, 1, 1, BEACON_UNSUPPORTED_GAME, 0);
    env = setup(4);
    put(image + 0x3d64fb8, 0);
    expect("title screen", env, 1, 1, BEACON_NOT_LOADED, 0);
    env = setup(4);
    put(menu + 0x80, 0x12345678);
    expect("unreadable pointer", env, 1, 1, BEACON_NOT_LOADED, 0);
    env = setup(4);
    put(view, 0);
    expect("wrong view", env, 1, 1, BEACON_INCONSISTENT, 0);
    env = setup(4);
    put(save, 0);
    expect("wrong save data", env, 1, 1, BEACON_INCONSISTENT, 0);
    env = setup(4);
    put(view + 0x338, at(save));
    expect("view uses another list", env, 1, 1, BEACON_INCONSISTENT, 0);
    env = setup(4);
    put(view + 0x330, 3);
    expect("icons differ from list", env, 1, 1, BEACON_INCONSISTENT, 0);
    env = setup(4);
    set_record(4, 9, 1, 1);
    expect("record written from outside", env, 1, 2, BEACON_INCONSISTENT, 0);
    env = setup(4);
    broken = 1;
    expect("no effect", env, 1, 1, BEACON_UNVERIFIED, 1);
    const int32_t reused[] = {1, 2, 3, 4, 0}, repeated[] = {1, 1, 2, 3, 0}, empty[] = {0, 1, 7};
    expect_order("creation order", setup_order(reused, 5), reused, 5, BEACON_OK);
    expect_order("no beacons", setup_order(reused, 0), reused, 0, BEACON_OK);
    expect_order("repeated slot", setup_order(repeated, 5), repeated, 5, BEACON_INCONSISTENT);
    expect_order("empty slot", setup_order(empty, 3), empty, 3, BEACON_INCONSISTENT);
    env = setup_order(reused, 5);
    put(save + 0xff8 + 0x30, 3);
    expect_order("invalid queue", env, reused, 5, BEACON_INCONSISTENT);
    env = setup_order(reused, 5);
    put(menu + 0x80, 0);
    expect_order("list before loading", env, reused, 5, BEACON_NOT_LOADED);
    for (uint32_t id = 1; id <= 5; id++)
        expect_remove("removes by ID", setup_order(reused, 5), id, BEACON_OK, 1);
    expect_remove("removes the last one", setup_order(empty, 1), 1, BEACON_OK, 1);
    expect_remove("unknown ID", setup_order(reused, 5), 6, BEACON_NOT_FOUND, 0);
    expect_remove("empty slot ID", setup_order(reused, 4), UINT32_MAX, BEACON_INCONSISTENT, 0);
    expect_remove("ID of an empty slot", setup_order(empty, 2), UINT32_MAX, BEACON_NOT_FOUND, 0);
    env = setup_order(reused, 5);
    memset(items, 0, sizeof items);
    expect_remove("missing item", env, 1, BEACON_INCONSISTENT, 0);
    env = setup_order(reused, 5);
    broken = 1;
    expect_remove("removal without effect", env, 3, BEACON_UNVERIFIED, 1);
    puts(failures ? "FAILED" : "PASS");
    return failures != 0;
}
