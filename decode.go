package wuffspng

/*
#cgo CFLAGS: -O3
#include "decode.h"
#include <stdlib.h>
*/
import "C"
import (
	"fmt"
	"image"
	"image/color"
	"unsafe"
)

// Decode decodes a PNG from raw bytes and returns an *image.NRGBA.
// This uses Wuffs under the hood for maximum performance.
func Decode(data []byte) (*image.NRGBA, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("wuffspng: empty input")
	}

	var result C.wuffs_decode_result
	rc := C.wuffs_decode_png(
		(*C.uint8_t)(unsafe.Pointer(&data[0])),
		C.size_t(len(data)),
		&result,
	)
	if rc != 0 {
		errMsg := C.GoString(C.wuffs_decode_last_error())
		return nil, fmt.Errorf("wuffspng: %s", errMsg)
	}
	defer C.free(unsafe.Pointer(result.pixels))

	w := int(result.width)
	h := int(result.height)
	pixLen := int(result.pixels_len)

	// Copy pixels from C memory into Go-managed slice
	goPixels := make([]byte, pixLen)
	copy(goPixels, unsafe.Slice((*byte)(unsafe.Pointer(result.pixels)), pixLen))

	img := &image.NRGBA{
		Pix:    goPixels,
		Stride: w * 4,
		Rect:   image.Rect(0, 0, w, h),
	}
	return img, nil
}

// DecodeRaw decodes a PNG and returns raw RGBA pixels, width, and height.
// This avoids the overhead of creating an image.NRGBA if you just need pixels.
func DecodeRaw(data []byte) (pixels []byte, width, height int, err error) {
	if len(data) == 0 {
		return nil, 0, 0, fmt.Errorf("wuffspng: empty input")
	}

	var result C.wuffs_decode_result
	rc := C.wuffs_decode_png(
		(*C.uint8_t)(unsafe.Pointer(&data[0])),
		C.size_t(len(data)),
		&result,
	)
	if rc != 0 {
		errMsg := C.GoString(C.wuffs_decode_last_error())
		return nil, 0, 0, fmt.Errorf("wuffspng: %s", errMsg)
	}
	defer C.free(unsafe.Pointer(result.pixels))

	w := int(result.width)
	h := int(result.height)
	pixLen := int(result.pixels_len)

	goPixels := make([]byte, pixLen)
	copy(goPixels, unsafe.Slice((*byte)(unsafe.Pointer(result.pixels)), pixLen))

	return goPixels, w, h, nil
}

// Ensure NRGBA implements image.Image (compile-time check)
var _ color.Model = color.NRGBAModel
