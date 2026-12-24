#include <stddef.h>

/* The DLL has no C runtime, but the compiler may still emit these symbols. */
int _fltused;

void *memset(void *out, int value, size_t size) {
    volatile unsigned char *p = out;
    while (size--) *p++ = (unsigned char)value;
    return out;
}

void *memcpy(void *out, const void *in, size_t size) {
    volatile unsigned char *p = out;
    const unsigned char *q = in;
    while (size--) *p++ = *q++;
    return out;
}
