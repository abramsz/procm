//go:build ignore

package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/png"
	"os"

	"golang.org/x/image/draw"
)

func main() {
	f, err := os.Open("docs/procm.png")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	src, err := png.Decode(f)
	if err != nil {
		panic(err)
	}

	sizes := []int{16, 32, 48, 64, 128, 256}
	var images [][]byte

	for _, size := range sizes {
		dst := image.NewRGBA(image.Rect(0, 0, size, size))
		draw.BiLinear.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Over, nil)
		var buf bytes.Buffer
		png.Encode(&buf, dst)
		images = append(images, buf.Bytes())
	}

	out, err := os.Create("docs/procm.ico")
	if err != nil {
		panic(err)
	}
	defer out.Close()

	binary.Write(out, binary.LittleEndian, uint16(0))
	binary.Write(out, binary.LittleEndian, uint16(1))
	binary.Write(out, binary.LittleEndian, uint16(len(sizes)))

	headerSize := 6 + 16*len(sizes)
	offset := headerSize

	for i, size := range sizes {
		w := uint8(size)
		h := uint8(size)
		if size >= 256 {
			w = 0
			h = 0
		}
		binary.Write(out, binary.LittleEndian, w)
		binary.Write(out, binary.LittleEndian, h)
		binary.Write(out, binary.LittleEndian, uint8(0))
		binary.Write(out, binary.LittleEndian, uint8(0))
		binary.Write(out, binary.LittleEndian, uint16(1))
		binary.Write(out, binary.LittleEndian, uint16(32))
		binary.Write(out, binary.LittleEndian, uint32(len(images[i])))
		binary.Write(out, binary.LittleEndian, uint32(offset))
		offset += len(images[i])
	}

	for _, img := range images {
		out.Write(img)
	}
}
