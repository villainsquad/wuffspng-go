#define WUFFS_IMPLEMENTATION
#define WUFFS_CONFIG__STATIC_FUNCTIONS
#define WUFFS_CONFIG__MODULES
#define WUFFS_CONFIG__MODULE__BASE
#define WUFFS_CONFIG__MODULE__ADLER32
#define WUFFS_CONFIG__MODULE__CRC32
#define WUFFS_CONFIG__MODULE__DEFLATE
#define WUFFS_CONFIG__MODULE__PNG
#define WUFFS_CONFIG__MODULE__ZLIB
#include "wuffs-v0.4.c"

#include "decode.h"
#include <stdlib.h>
#include <string.h>

static const char* g_last_error = NULL;

const char* wuffs_decode_last_error(void) {
    return g_last_error ? g_last_error : "unknown error";
}

int wuffs_decode_png(
    const uint8_t* src_data,
    size_t         src_len,
    wuffs_decode_result* result)
{
    g_last_error = NULL;
    memset(result, 0, sizeof(*result));

    // Allocate decoder on heap (~500KB, too large for stack)
    wuffs_png__decoder* dec = wuffs_png__decoder__alloc();
    if (!dec) {
        g_last_error = "failed to allocate decoder";
        return 1;
    }

    // Wrap input data
    wuffs_base__io_buffer src = wuffs_base__ptr_u8__reader(
        (uint8_t*)src_data, src_len, true);

    // Decode image config (reads PNG header)
    wuffs_base__image_config ic;
    memset(&ic, 0, sizeof(ic));
    wuffs_base__status status =
        wuffs_png__decoder__decode_image_config(dec, &ic, &src);
    if (status.repr) {
        g_last_error = wuffs_base__status__message(&status);
        free(dec);
        return 2;
    }

    uint32_t w = wuffs_base__pixel_config__width(&ic.pixcfg);
    uint32_t h = wuffs_base__pixel_config__height(&ic.pixcfg);

    // Request RGBA output
    wuffs_base__pixel_config__set(
        &ic.pixcfg,
        WUFFS_BASE__PIXEL_FORMAT__RGBA_NONPREMUL,
        WUFFS_BASE__PIXEL_SUBSAMPLING__NONE,
        w, h);

    // Allocate pixel buffer
    uint64_t pixbuf_len = wuffs_base__pixel_config__pixbuf_len(&ic.pixcfg);
    if (pixbuf_len > SIZE_MAX) {
        g_last_error = "image too large";
        free(dec);
        return 3;
    }
    uint8_t* pixbuf_mem = (uint8_t*)malloc((size_t)pixbuf_len);
    if (!pixbuf_mem) {
        g_last_error = "failed to allocate pixel buffer";
        free(dec);
        return 4;
    }

    wuffs_base__pixel_buffer pb;
    memset(&pb, 0, sizeof(pb));
    status = wuffs_base__pixel_buffer__set_from_slice(
        &pb, &ic.pixcfg,
        wuffs_base__make_slice_u8(pixbuf_mem, (size_t)pixbuf_len));
    if (status.repr) {
        g_last_error = wuffs_base__status__message(&status);
        free(pixbuf_mem);
        free(dec);
        return 5;
    }

    // Allocate work buffer
    uint64_t workbuf_len = wuffs_png__decoder__workbuf_len(dec).max_incl;
    uint8_t* workbuf_mem = NULL;
    if (workbuf_len > 0) {
        if (workbuf_len > SIZE_MAX) {
            g_last_error = "work buffer too large";
            free(pixbuf_mem);
            free(dec);
            return 6;
        }
        workbuf_mem = (uint8_t*)malloc((size_t)workbuf_len);
        if (!workbuf_mem) {
            g_last_error = "failed to allocate work buffer";
            free(pixbuf_mem);
            free(dec);
            return 7;
        }
    }

    // Decode the frame
    status = wuffs_png__decoder__decode_frame(
        dec, &pb, &src,
        WUFFS_BASE__PIXEL_BLEND__SRC,
        wuffs_base__make_slice_u8(workbuf_mem, workbuf_len > 0 ? (size_t)workbuf_len : 0),
        NULL);

    free(workbuf_mem);
    free(dec);

    if (status.repr) {
        g_last_error = wuffs_base__status__message(&status);
        free(pixbuf_mem);
        return 8;
    }

    result->width      = w;
    result->height     = h;
    result->pixels     = pixbuf_mem;
    result->pixels_len = (size_t)(w * h * 4);
    return 0;
}
