#ifndef WUFFS_PNG_DECODE_H
#define WUFFS_PNG_DECODE_H

#include <stdint.h>
#include <stddef.h>

typedef struct {
    uint32_t width;
    uint32_t height;
    uint8_t* pixels;     // RGBA, 4 bytes per pixel, caller must free()
    size_t   pixels_len; // width * height * 4
} wuffs_decode_result;

// Decode a PNG from memory into RGBA pixels.
// Returns 0 on success, non-zero on error.
// On success, caller must free(result->pixels).
int wuffs_decode_png(
    const uint8_t* src_data,
    size_t         src_len,
    wuffs_decode_result* result);

// Returns a human-readable error string for the last decode error.
const char* wuffs_decode_last_error(void);

#endif
