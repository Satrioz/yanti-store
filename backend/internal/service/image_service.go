package service

import (
	"bytes"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"image"
	"image/jpeg"
	_ "image/png" // register PNG decoder
	"io"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp" // register WebP decoder

	"github.com/Satrioz/yanti-store/internal/domain"
)

const (
	MaxUploadBytes = 10 << 20 // 10 MiB per photo
	fullMaxSide    = 1200
	thumbMaxSide   = 400
	jpegQuality    = 80
	maxPixels      = 40_000_000 // refuse decompression bombs
)

// ImageService turns uploaded photos into a resized image and thumbnail.
//
// Output is JPEG: Go has no pure-Go *lossy* WebP encoder, and a q80 JPEG at
// 1200px is ~100–200 KB, close to WebP for photos. Re-encoding also drops
// EXIF metadata (e.g. GPS location from phone cameras).
type ImageService struct {
	dir    string // filesystem directory, e.g. data/uploads
	urlDir string // URL prefix, e.g. /uploads
}

// NewImageService stores files in dir, served at urlDir.
func NewImageService(dir, urlDir string) *ImageService {
	return &ImageService{dir: dir, urlDir: strings.TrimSuffix(urlDir, "/")}
}

// Save decodes r (JPEG, PNG or WebP), fixes phone-camera rotation, and
// writes a full-size and a thumbnail JPEG. Returns their URL paths.
func (s *ImageService) Save(productID int, r io.Reader) (full, thumb string, err error) {
	data, err := io.ReadAll(io.LimitReader(r, MaxUploadBytes+1))
	if err != nil {
		return "", "", err
	}
	if len(data) > MaxUploadBytes {
		return "", "", domain.NewError(domain.ErrInvalidInput, "foto maksimal 10 MB")
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return "", "", domain.NewError(domain.ErrInvalidInput, "file bukan foto JPG, PNG, atau WebP")
	}
	if cfg.Width*cfg.Height > maxPixels {
		return "", "", domain.NewError(domain.ErrInvalidInput, "resolusi foto terlalu besar")
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return "", "", domain.NewError(domain.ErrInvalidInput, "foto rusak atau tidak bisa dibaca")
	}
	img = applyOrientation(img, jpegOrientation(data))

	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		return "", "", err
	}
	suffix := make([]byte, 6)
	rand.Read(suffix)
	base := fmt.Sprintf("p%d-%s", productID, hex.EncodeToString(suffix))

	fullName, thumbName := base+".jpg", base+"-thumb.jpg"
	if err := writeJPEG(filepath.Join(s.dir, fullName), resize(img, fullMaxSide)); err != nil {
		return "", "", err
	}
	if err := writeJPEG(filepath.Join(s.dir, thumbName), resize(img, thumbMaxSide)); err != nil {
		return "", "", err
	}
	return s.urlDir + "/" + fullName, s.urlDir + "/" + thumbName, nil
}

// Delete removes files previously returned by Save. Unknown paths are ignored.
func (s *ImageService) Delete(urlPaths ...string) {
	for _, p := range urlPaths {
		name := strings.TrimPrefix(p, s.urlDir+"/")
		if p == "" || name == p || strings.ContainsAny(name, `/\`) {
			continue
		}
		os.Remove(filepath.Join(s.dir, name))
	}
}

func resize(src image.Image, maxSide int) image.Image {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= maxSide && h <= maxSide {
		return src
	}
	if w >= h {
		h = h * maxSide / w
		w = maxSide
	} else {
		w = w * maxSide / h
		h = maxSide
	}
	dst := image.NewRGBA(image.Rect(0, 0, max(w, 1), max(h, 1)))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, b, draw.Src, nil)
	return dst
}

func writeJPEG(path string, img image.Image) error {
	// PNGs with transparency would turn black: paint on white first.
	rgba := image.NewRGBA(img.Bounds())
	draw.Draw(rgba, rgba.Bounds(), image.White, image.Point{}, draw.Src)
	draw.Draw(rgba, rgba.Bounds(), img, img.Bounds().Min, draw.Over)

	tmp := path + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if err := jpeg.Encode(f, rgba, &jpeg.Options{Quality: jpegQuality}); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// jpegOrientation reads the EXIF Orientation tag (1–8) of a JPEG; 1 if absent.
func jpegOrientation(data []byte) int {
	if len(data) < 4 || data[0] != 0xFF || data[1] != 0xD8 {
		return 1
	}
	i := 2
	for i+4 <= len(data) {
		if data[i] != 0xFF {
			return 1
		}
		marker := data[i+1]
		size := int(binary.BigEndian.Uint16(data[i+2:]))
		if marker == 0xDA || size < 2 || i+2+size > len(data) {
			return 1 // start of scan: no EXIF before image data
		}
		seg := data[i+4 : i+2+size]
		if marker == 0xE1 && len(seg) > 14 && string(seg[:6]) == "Exif\x00\x00" {
			return tiffOrientation(seg[6:])
		}
		i += 2 + size
	}
	return 1
}

func tiffOrientation(t []byte) int {
	if len(t) < 8 {
		return 1
	}
	var bo binary.ByteOrder
	switch string(t[:2]) {
	case "II":
		bo = binary.LittleEndian
	case "MM":
		bo = binary.BigEndian
	default:
		return 1
	}
	ifd := int(bo.Uint32(t[4:]))
	if ifd+2 > len(t) {
		return 1
	}
	n := int(bo.Uint16(t[ifd:]))
	for k := 0; k < n; k++ {
		e := ifd + 2 + k*12
		if e+12 > len(t) {
			return 1
		}
		if bo.Uint16(t[e:]) == 0x0112 { // Orientation
			if o := int(bo.Uint16(t[e+8:])); o >= 1 && o <= 8 {
				return o
			}
			return 1
		}
	}
	return 1
}

// applyOrientation rotates/flips img so it displays upright.
func applyOrientation(img image.Image, o int) image.Image {
	if o <= 1 || o > 8 {
		return img
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	swap := o >= 5
	dw, dh := w, h
	if swap {
		dw, dh = h, w
	}
	dst := image.NewRGBA(image.Rect(0, 0, dw, dh))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var dx, dy int
			switch o {
			case 2:
				dx, dy = w-1-x, y
			case 3:
				dx, dy = w-1-x, h-1-y
			case 4:
				dx, dy = x, h-1-y
			case 5:
				dx, dy = y, x
			case 6:
				dx, dy = h-1-y, x
			case 7:
				dx, dy = h-1-y, w-1-x
			case 8:
				dx, dy = y, w-1-x
			}
			dst.Set(dx, dy, img.At(b.Min.X+x, b.Min.Y+y))
		}
	}
	return dst
}
