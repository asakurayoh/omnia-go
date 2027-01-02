package images

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"
)

func encoded(t *testing.T, picture image.Image, asJPEG bool) []byte {
	t.Helper()
	var file bytes.Buffer
	err := png.Encode(&file, picture)
	if asJPEG {
		file.Reset()
		err = jpeg.Encode(&file, picture, nil)
	}
	if err != nil {
		t.Fatal(err)
	}

	return file.Bytes()
}

// plain is a picture of one color, with its top left quarter in red.
func plain(width, height int, other color.Color) *image.NRGBA {
	picture := image.NewNRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width {
			picture.Set(x, y, other)
			if x < width/2 && y < height/2 {
				picture.Set(x, y, color.NRGBA{R: 255, A: 255})
			}
		}
	}

	return picture
}

func thumbnail(t *testing.T, file []byte) (image.Image, string) {
	t.Helper()
	contents, extension, err := Thumbnail(t.Context(), bytes.NewReader(file))
	if err != nil {
		t.Fatal(err)
	}
	picture, _, err := image.Decode(bytes.NewReader(contents))
	if err != nil {
		t.Fatal(err)
	}

	return picture, extension
}

func TestASmallCopyKeepsTheProportions(t *testing.T) {
	blue := color.NRGBA{B: 255, A: 255}
	for name, c := range map[string]struct {
		picture       image.Image
		width, height int
		extension     string
	}{
		"wide":        {plain(1600, 400, blue), 800, 200, "jpg"},
		"tall":        {plain(300, 1200, blue), 200, 800, "jpg"},
		"small":       {plain(40, 30, blue), 40, 30, "jpg"},
		"very narrow": {plain(4000, 2, blue), 800, 1, "jpg"},
		"transparent": {plain(1000, 1000, color.NRGBA{}), 800, 800, "png"},
	} {
		t.Run(name, func(t *testing.T) {
			small, extension := thumbnail(t, encoded(t, c.picture, false))
			if got := small.Bounds().Size(); got != image.Pt(c.width, c.height) || extension != c.extension {
				t.Errorf("the copy is a %s of %v", extension, got)
			}
		})
	}
}

// withOrientation adds the EXIF tag to a JPEG image, as a camera does.
func withOrientation(file []byte, value uint16, order binary.AppendByteOrder) []byte {
	tiff := []byte("MM")
	if order == binary.AppendByteOrder(binary.LittleEndian) {
		tiff = []byte("II")
	}
	tiff = order.AppendUint16(tiff, 42)
	tiff = order.AppendUint32(tiff, 8)
	tiff = order.AppendUint16(tiff, 1)
	tiff = order.AppendUint16(tiff, 0x0112)
	tiff = order.AppendUint16(tiff, 3)
	tiff = order.AppendUint32(tiff, 1)
	tiff = order.AppendUint16(tiff, value)
	tiff = append(tiff, 0, 0, 0, 0, 0, 0)
	content := append([]byte("Exif\x00\x00"), tiff...)
	segment := binary.BigEndian.AppendUint16([]byte{0xFF, 0xD8, 0xFF, 0xE1}, uint16(len(content)+2))

	return append(append(segment, content...), file[2:]...)
}

func TestASmallCopyIsUpright(t *testing.T) {
	file := encoded(t, plain(80, 40, color.NRGBA{B: 255, A: 255}), true)
	// Where the red corner goes, for each orientation: right, bottom.
	for value, corner := range map[uint16][2]bool{
		1: {false, false}, 2: {true, false}, 3: {true, true}, 4: {false, true},
		5: {false, false}, 6: {true, false}, 7: {true, true}, 8: {false, true},
		9: {false, false},
	} {
		for _, order := range []binary.AppendByteOrder{binary.BigEndian, binary.LittleEndian} {
			small, _ := thumbnail(t, withOrientation(file, value, order))
			size := small.Bounds().Size()
			if turned := value >= 5 && value <= 8; turned != (size == image.Pt(40, 80)) {
				t.Errorf("orientation %d gives %v", value, size)
			}
			x, y := size.X/4, size.Y/4
			if corner[0] {
				x = size.X * 3 / 4
			}
			if corner[1] {
				y = size.Y * 3 / 4
			}
			if r, _, b, _ := small.At(x, y).RGBA(); r < b {
				t.Errorf("orientation %d puts the red corner elsewhere", value)
			}
		}
	}
}

func TestDamagedAndHugeImagesAreRefused(t *testing.T) {
	whole := encoded(t, plain(100, 100, color.NRGBA{B: 255, A: 255}), false)
	animated, err := base64.StdEncoding.DecodeString("UklGRoQAAABXRUJQVlA4WAoAAAACAAAAAwAAAwAAQU5JTQYAAAAAAAAAAABBTk1GKAAAAAAAAAAAAAMAAAMAAGQAAAJWUDhMDwAAAC8DwAAABxD9j/4HIqL/AQBBTk1GKAAAAAAAAAAAAAMAAAMAAGQAAABWUDhMDwAAAC8DwAAABxDR//4HIqL/AQA=")
	if err != nil {
		t.Fatal(err)
	}
	// A PNG header that claims other sides, in a file of a few bytes.
	claiming := func(width, height uint32) []byte {
		file := bytes.Clone(whole)
		binary.BigEndian.PutUint32(file[16:], width)
		binary.BigEndian.PutUint32(file[20:], height)
		binary.BigEndian.PutUint32(file[29:], crc32.ChecksumIEEE(file[12:29]))

		return file
	}

	for name, c := range map[string]struct {
		file []byte
		want error
	}{
		"cut short":    {whole[:len(whole)/2], ErrUnreadable},
		"not an image": {[]byte("hello"), ErrUnreadable},
		"huge":         {claiming(10_000, 10_000), ErrTooManyPixels},
		"very narrow":  {claiming(1, 60_000_000), ErrTooManyPixels},
		// The decoder reads still WebP images only.
		"animated WebP": {animated, ErrUnreadable},
	} {
		if _, _, err := Thumbnail(t.Context(), bytes.NewReader(c.file)); !errors.Is(err, c.want) {
			t.Errorf("%s gives %v", name, err)
		}
	}
}
