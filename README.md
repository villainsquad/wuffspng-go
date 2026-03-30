# wuffspng-go

A fast PNG decoder for Go, powered by the [Wuffs](https://github.com/google/wuffs) library via CGO.

## Why?

The standard library `image/png` is pure Go and prioritizes correctness and portability. This package uses Wuffs — a memory-safe C library designed for high-throughput image decoding — to provide significantly faster PNG decoding when CGO is available.

## Requirements

- Go 1.22+
- A C compiler (Tested with gcc x86_64-posix-seh-rev1 15.2.0)
- CGO enabled (`CGO_ENABLED=1`, which is the default)

## Install

```bash
go get github.com/rdisruptorpost/wuffspng-go
```

## Usage

```go
package main

import (
	"fmt"
	"os"

	wuffspng "github.com/rdisruptorpost/wuffspng-go"
)

func main() {
	data, err := os.ReadFile("image.png")
	if err != nil {
		panic(err)
	}

	// Decode into *image.NRGBA
	img, err := wuffspng.Decode(data)
	if err != nil {
		panic(err)
	}
	fmt.Printf("Decoded %dx%d image\n", img.Bounds().Dx(), img.Bounds().Dy())

	// Or decode into raw RGBA pixels
	pixels, w, h, err := wuffspng.DecodeRaw(data)
	if err != nil {
		panic(err)
	}
	fmt.Printf("Raw: %dx%d, %d bytes\n", w, h, len(pixels))
}
```

## API

### `Decode(data []byte) (*image.NRGBA, error)`

Decodes a PNG from raw bytes and returns a standard library `*image.NRGBA`.

### `DecodeRaw(data []byte) (pixels []byte, width, height int, err error)`

Decodes a PNG and returns raw RGBA pixel bytes with dimensions. More efficient if you don't need the `image.NRGBA` wrapper.

## License

MIT. The bundled Wuffs library (`wuffs-v0.4.c`) is licensed under Apache-2.0 OR MIT.
