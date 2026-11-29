package terminal

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/png"
	"io"
	"strings"
)

// PixelTexturePreview writes a single image using an explicitly selected
// terminal graphics protocol. The caller supplies bounded pixel dimensions.
func PixelTexturePreview(out io.Writer, src image.Image, width, height int, protocol string) error {
	if width < 1 || height < 1 || width > 768 || height > 768 || src.Bounds().Empty() {
		return fmt.Errorf("invalid pixel preview dimensions")
	}
	switch protocol {
	case "kitty":
		return kittyPreview(out, src, width, height)
	case "sixel":
		_, err := io.WriteString(out, sixelPreview(src, width, height))
		return err
	default:
		return fmt.Errorf("unknown image protocol %q", protocol)
	}
}

func kittyPreview(out io.Writer, src image.Image, width, height int) error {
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width {
			img.Set(x, y, imageSample(src, x, y, width, height))
		}
	}
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, img); err != nil {
		return err
	}
	payload := base64.StdEncoding.EncodeToString(encoded.Bytes())
	control := "a=T,f=100,q=2,"
	for len(payload) > 0 {
		size := min(len(payload), 4096)
		more := 0
		if size < len(payload) {
			more = 1
		}
		if _, err := fmt.Fprintf(out, "\x1b_G%sm=%d;%s\x1b\\", control, more, payload[:size]); err != nil {
			return err
		}
		control = ""
		payload = payload[size:]
	}
	return nil
}

// Sixel uses a portable 64-color RGB cube. RGB percentages define the same
// palette in every terminal, independent of its ANSI text theme.
func sixelPreview(src image.Image, width, height int) string {
	pixels := make([]uint8, width*height)
	var used [64]bool
	for y := range height {
		for x := range width {
			c := textureSample(src, x, y, width, height)
			level := func(v uint8) uint8 { return uint8((int(v)*3 + 127) / 255) }
			index := level(c.R)*16 + level(c.G)*4 + level(c.B)
			pixels[y*width+x] = index
			used[index] = true
		}
	}
	var out strings.Builder
	fmt.Fprintf(&out, "\x1bP0;0;0q\"1;1;%d;%d", width, height)
	for i, present := range used {
		if present {
			fmt.Fprintf(&out, "#%d;2;%d;%d;%d", i, (i/16)*100/3, (i/4%4)*100/3, (i%4)*100/3)
		}
	}
	band := make([]byte, width)
	for y := 0; y < height; y += 6 {
		if y > 0 {
			out.WriteByte('-')
		}
		first := true
		for i, present := range used {
			if !present {
				continue
			}
			clear(band)
			end := 0
			for dy := range min(6, height-y) {
				for x, c := range pixels[(y+dy)*width : (y+dy+1)*width] {
					if int(c) == i {
						band[x] |= 1 << dy
						end = max(end, x+1)
					}
				}
			}
			if end == 0 {
				continue
			}
			if !first {
				out.WriteByte('$')
			}
			first = false
			fmt.Fprintf(&out, "#%d", i)
			writeSixelRun(&out, band[:end])
		}
	}
	out.WriteString("\x1b\\")
	return out.String()
}

func writeSixelRun(out *strings.Builder, band []byte) {
	for start := 0; start < len(band); {
		end := start + 1
		for end < len(band) && band[end] == band[start] {
			end++
		}
		n, ch := end-start, band[start]+'?'
		if n > 3 {
			fmt.Fprintf(out, "!%d%c", n, ch)
		} else {
			for range n {
				out.WriteByte(ch)
			}
		}
		start = end
	}
}
