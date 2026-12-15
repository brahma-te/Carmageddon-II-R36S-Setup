package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
)

// carma2.exe in the GOG release has a 32x32, 16-color Windows icon.
// Read only the icon bitmap, not the program code. No executable is run,
// distributed or added to the generated application directory.
func readIcon(path string) *image.NRGBA {
	info, err := local(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 4<<20 {
		return nil
	}
	b, err := os.ReadFile(path)
	if err != nil || len(b) < 2 || string(b[:2]) != "MZ" {
		return nil
	}
	// BITMAPINFOHEADER describes the image and a one-bit transparency mask.
	signature := []byte{40, 0, 0, 0, 32, 0, 0, 0, 64, 0, 0, 0, 1, 0, 4, 0, 0, 0, 0, 0}
	off := bytes.Index(b, signature)
	if off < 0 || len(b)-off < 40+64+512+128 {
		return nil
	}
	dib := b[off:]
	if binary.LittleEndian.Uint32(dib[20:24]) != 512 {
		return nil
	}
	palette, pixels, mask := dib[40:104], dib[104:616], dib[616:744]
	img := image.NewNRGBA(image.Rect(0, 0, 32, 32))
	for y := 0; y < 32; y++ {
		for x := 0; x < 32; x++ {
			if mask[y*4+x/8]&(0x80>>(x%8)) != 0 {
				continue
			}
			index := (pixels[y*16+x/2] >> (4 * (1 - x%2))) & 15
			i := int(index) * 4
			img.SetNRGBA(x, 31-y, color.NRGBA{palette[i+2], palette[i+1], palette[i], 255})
		}
	}
	return img
}

func saveIcon(img *image.NRGBA, path string, size int) error {
	scaled := image.NewNRGBA(image.Rect(0, 0, size, size))
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			scaled.SetNRGBA(x, y, img.NRGBAAt(x*32/size, y*32/size))
		}
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	err = png.Encode(f, scaled)
	closed := f.Close()
	if err != nil {
		return err
	}
	return closed
}
func addIcon(files []asset, dir string) {
	for _, file := range files {
		if file.name != "DATA.TWT" {
			continue
		}
		path, err := pick(filepath.Dir(file.path), "carma2.exe", false)
		if err != nil || path == "" {
			return
		}
		img := readIcon(path)
		if img == nil {
			fmt.Println("Icon format not recognized. The game can still run.")
			return
		}
		for name, size := range map[string]int{"cover.png": 480, "thumb.png": 256} {
			if err = saveIcon(img, filepath.Join(dir, name), size); err != nil && !os.IsExist(err) {
				fmt.Println("Optional artwork:", err)
			}
		}
		return
	}
}
