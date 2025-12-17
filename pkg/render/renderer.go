package render

import (
	"bytes"
	"io"
	"strconv"
)

type Mode string

const (
	ModeColor   Mode = "color"
	ModeBraille Mode = "braille"
	ModeBWHigh  Mode = "bw-high"
)

// Renderer handles converting frames to ANSI escape sequences.
type Renderer struct {
	Cols      int
	Rows      int
	Mode      Mode
	Grayscale bool
	buf       bytes.Buffer
}

// New creates a new Renderer.
func New(cols, rows int, mode Mode) *Renderer {
	return &Renderer{
		Cols:      cols,
		Rows:      rows,
		Mode:      mode,
		Grayscale: mode == ModeBWHigh,
	}
}

func clamp(v int) int {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return v
}

// Render dispatches to the correct rendering method.
func (r *Renderer) Render(w io.Writer, frame []byte) error {
	if r.Mode == ModeBWHigh {
		return r.renderBrailleBW(w, frame)
	}
	if r.Mode == ModeBraille {
		return r.renderBraille(w, frame)
	}
	return r.renderHalfBlock(w, frame)
}

func (r *Renderer) renderHalfBlock(w io.Writer, frame []byte) error {
	r.buf.Reset()
	r.buf.WriteString("\x1b[H")

	pw := r.Cols
	ph := r.Rows * 2

	for y := 0; y < ph; y += 2 {
		for x := 0; x < pw; x++ {
			topIdx := ((y)*pw + x) * 3
			var tr, tg, tb int
			if topIdx+2 < len(frame) {
				tr, tg, tb = int(frame[topIdx]), int(frame[topIdx+1]), int(frame[topIdx+2])
			}

			botIdx := ((y+1)*pw + x) * 3
			var br, bg, bb int
			if botIdx+2 < len(frame) {
				br, bg, bb = int(frame[botIdx]), int(frame[botIdx+1]), int(frame[botIdx+2])
			}

			r.buf.WriteString("\x1b[38;2;")
			r.buf.WriteString(strconv.Itoa(tr))
			r.buf.WriteByte(';')
			r.buf.WriteString(strconv.Itoa(tg))
			r.buf.WriteByte(';')
			r.buf.WriteString(strconv.Itoa(tb))
			r.buf.WriteString("m\x1b[48;2;")
			r.buf.WriteString(strconv.Itoa(br))
			r.buf.WriteByte(';')
			r.buf.WriteString(strconv.Itoa(bg))
			r.buf.WriteByte(';')
			r.buf.WriteString(strconv.Itoa(bb))
			r.buf.WriteString("m▀")
		}
		r.buf.WriteString("\x1b[0m")
		if y < ph-2 {
			r.buf.WriteByte('\n')
		}
	}
	_, err := w.Write(r.buf.Bytes())
	return err
}

func (r *Renderer) renderBraille(w io.Writer, frame []byte) error {
	r.buf.Reset()
	r.buf.WriteString("\x1b[H")

	pw := r.Cols * 2
	dotMap := [4][2]int{
		{0x1, 0x8},
		{0x2, 0x10},
		{0x4, 0x20},
		{0x40, 0x80},
	}

	for y := 0; y < r.Rows; y++ {
		for x := 0; x < r.Cols; x++ {
			var minLum, maxLum = 255, 0
			var lums [4][2]int
			var rSum, gSum, bSum int

			baseY := y * 4
			baseX := x * 2

			for dy := 0; dy < 4; dy++ {
				for dx := 0; dx < 2; dx++ {
					idx := ((baseY+dy)*pw + (baseX + dx)) * 3
					if idx+2 >= len(frame) {
						continue
					}
					fr, fg, fb := int(frame[idx]), int(frame[idx+1]), int(frame[idx+2])
					lum := (fr + fg + fb) / 3
					lums[dy][dx] = lum
					if lum < minLum {
						minLum = lum
					}
					if lum > maxLum {
						maxLum = lum
					}

					rSum += fr
					gSum += fg
					bSum += fb
				}
			}

			threshold := (minLum + maxLum) / 2

			var runeBits int
			var fgCount, bgCount int
			var fgR, fgG, fgB int
			var bgR, bgG, bgB int

			for dy := 0; dy < 4; dy++ {
				for dx := 0; dx < 2; dx++ {
					idx := ((baseY+dy)*pw + (baseX + dx)) * 3
					if idx+2 >= len(frame) {
						continue
					}
					fr, fg, fb := int(frame[idx]), int(frame[idx+1]), int(frame[idx+2])

					if lums[dy][dx] > threshold {
						runeBits |= dotMap[dy][dx]
						fgR += fr
						fgG += fg
						fgB += fb
						fgCount++
					} else {
						bgR += fr
						bgG += fg
						bgB += fb
						bgCount++
					}
				}
			}

			if fgCount > 0 {
				fgR /= fgCount
				fgG /= fgCount
				fgB /= fgCount
			}
			if bgCount > 0 {
				bgR /= bgCount
				bgG /= bgCount
				bgB /= bgCount
			}

			r.buf.WriteString("\x1b[38;2;")
			r.buf.WriteString(strconv.Itoa(fgR))
			r.buf.WriteByte(';')
			r.buf.WriteString(strconv.Itoa(fgG))
			r.buf.WriteByte(';')
			r.buf.WriteString(strconv.Itoa(fgB))
			r.buf.WriteString("m\x1b[48;2;")
			r.buf.WriteString(strconv.Itoa(bgR))
			r.buf.WriteByte(';')
			r.buf.WriteString(strconv.Itoa(bgG))
			r.buf.WriteByte(';')
			r.buf.WriteString(strconv.Itoa(bgB))
			r.buf.WriteString("m")

			r.buf.WriteRune(rune(0x2800 + runeBits))
		}
		r.buf.WriteString("\x1b[0m")
		if y < r.Rows-1 {
			r.buf.WriteByte('\n')
		}
	}

	_, err := w.Write(r.buf.Bytes())
	return err
}

func (r *Renderer) renderBrailleBW(w io.Writer, frame []byte) error {
	r.buf.Reset()
	r.buf.WriteString("\x1b[H")
	// Set global color: White text on Black background
	r.buf.WriteString("\x1b[37m\x1b[40m")

	pw := r.Cols * 2
	dotMap := [4][2]int{
		{0x1, 0x8},
		{0x2, 0x10},
		{0x4, 0x20},
		{0x40, 0x80},
	}

	for y := 0; y < r.Rows; y++ {
		for x := 0; x < r.Cols; x++ {
			baseY := y * 4
			baseX := x * 2

			var minLum, maxLum byte = 255, 0

			// First pass: find dynamic range in this cell
			for dy := 0; dy < 4; dy++ {
				for dx := 0; dx < 2; dx++ {
					idx := (baseY+dy)*pw + (baseX + dx)
					if idx >= len(frame) {
						continue
					}
					lum := frame[idx]
					if lum < minLum {
						minLum = lum
					}
					if lum > maxLum {
						maxLum = lum
					}
				}
			}

			// Adaptive threshold
			threshold := (int(minLum) + int(maxLum)) / 2

			var runeBits int
			for dy := 0; dy < 4; dy++ {
				for dx := 0; dx < 2; dx++ {
					idx := (baseY+dy)*pw + (baseX + dx)
					if idx >= len(frame) {
						continue
					}
					if int(frame[idx]) > threshold {
						runeBits |= dotMap[dy][dx]
					}
				}
			}

			r.buf.WriteRune(rune(0x2800 + runeBits))
		}
		if y < r.Rows-1 {
			r.buf.WriteByte('\n')
		}
	}

	// Reset colors at the very end
	r.buf.WriteString("\x1b[0m")

	_, err := w.Write(r.buf.Bytes())
	return err
}
