package images

import (
	"bufio"
	"encoding/binary"
	"image"
	"io"
)

// orientation is how a camera says that it was held: the value of the EXIF tag of the
// same name, from 1 to 8. Browsers turn the image by themselves, decoders don't.
type orientation uint16

const upright orientation = 1

// orientationOf reads the orientation of a JPEG image. Without a valid one, it is upright.
func orientationOf(file io.Reader) orientation {
	reader := bufio.NewReader(file)
	var start [2]byte
	if _, err := io.ReadFull(reader, start[:]); err != nil || start != [2]byte{0xFF, 0xD8} {
		return upright
	}
	for {
		// A segment: its marker, its length with these two bytes, then its content.
		var header [4]byte
		if _, err := io.ReadFull(reader, header[:]); err != nil || header[0] != 0xFF {
			return upright
		}
		length := int(binary.BigEndian.Uint16(header[2:])) - 2
		// The image itself starts: what describes it comes before.
		if header[1] == 0xDA || length < 0 {
			return upright
		}
		content := make([]byte, length)
		if _, err := io.ReadFull(reader, content); err != nil {
			return upright
		}
		if header[1] == 0xE1 && length > 6 && string(content[:6]) == "Exif\x00\x00" {
			return orientationIn(content[6:])
		}
	}
}

// orientationIn finds the tag in the first directory of EXIF data, which has the
// structure of a TIFF file.
func orientationIn(tiff []byte) orientation {
	if len(tiff) < 8 {
		return upright
	}
	var order binary.ByteOrder = binary.BigEndian
	if string(tiff[:2]) == "II" {
		order = binary.LittleEndian
	}
	directory := uint64(order.Uint32(tiff[4:]))
	if directory+2 > uint64(len(tiff)) {
		return upright
	}
	entries := tiff[directory+2:]
	for range order.Uint16(tiff[directory:]) {
		if len(entries) < 12 {
			return upright
		}
		if order.Uint16(entries) == 0x0112 {
			if value := orientation(order.Uint16(entries[8:])); value >= 1 && value <= 8 {
				return value
			}

			return upright
		}
		entries = entries[12:]
	}

	return upright
}

// apply returns the image as it was seen through the camera.
func (o orientation) apply(from *image.NRGBA) *image.NRGBA {
	if o <= upright {
		return from
	}
	width, height := from.Bounds().Dx(), from.Bounds().Dy()
	size := image.Rect(0, 0, width, height)
	if o >= 5 {
		size = image.Rect(0, 0, height, width)
	}
	to := image.NewNRGBA(size)
	for y := range height {
		for x := range width {
			var u, v int
			switch o {
			case 2:
				u, v = width-1-x, y
			case 3:
				u, v = width-1-x, height-1-y
			case 4:
				u, v = x, height-1-y
			case 5:
				u, v = y, x
			case 6:
				u, v = height-1-y, x
			case 7:
				u, v = height-1-y, width-1-x
			case 8:
				u, v = y, width-1-x
			}
			to.SetNRGBA(u, v, from.NRGBAAt(x, y))
		}
	}

	return to
}
