//go:build js && wasm

// Command site is the WebAssembly module of the try-it page. It hashes an image
// in the browser with the packages the /hash endpoint uses, and with its
// default pixel limit and BlurHash components.
package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"syscall/js"

	"github.com/superiority-dev/blurb/internal/colors"
	"github.com/superiority-dev/blurb/internal/decode"
	"github.com/superiority-dev/blurb/internal/header"
	"github.com/superiority-dev/blurb/internal/lqip"
	"github.com/superiority-dev/blurhash"
	"github.com/superiority-dev/thumbhash"
)

// maxPixels is the most pixels an image may have, the service's default.
const maxPixels = 50_000_000

// xComponents is the number of horizontal BlurHash components, the service's
// default.
const xComponents = 4

// yComponents is the number of vertical BlurHash components, the service's
// default.
const yComponents = 3

// blurHashPreviewSide is the width and height the BlurHash preview is decoded
// to, in pixels. The page stretches it to the image's aspect ratio.
const blurHashPreviewSide = 32

// asEncoded is the punch, BlurHash's contrast factor, that leaves the hash's
// colors as encoded.
const asEncoded = 1

// errTooManyPixels is returned for an image of more than maxPixels pixels.
var errTooManyPixels = fmt.Errorf("image has more than %d pixels", maxPixels)

func main() {
	js.Global().Set("blurbHash", js.FuncOf(hashJS))
	select {}
}

// hashJS hashes the image in the Uint8Array args[0] and returns hash's result,
// or {error: message} when hash fails.
func hashJS(_ js.Value, args []js.Value) any {
	data := make([]byte, args[0].Length())
	js.CopyBytesToGo(data, args[0])

	res, err := hash(data)
	if err != nil {
		return map[string]any{"error": err.Error()}
	}

	return res
}

// hash returns, under the /hash endpoint's JSON names, the BlurHash, ThumbHash,
// LQIP, color, size, format and alpha of the image in data, and the BlurHash
// and ThumbHash decoded back to PNG data URIs.
func hash(data []byte) (map[string]any, error) {
	info, rest, err := header.Read(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}

	if int64(info.Width)*int64(info.Height) > maxPixels {
		return nil, errTooManyPixels
	}

	small, alpha, err := decode.Small(rest, info)
	if err != nil {
		return nil, err
	}

	blurHash, err := blurhash.Encode(xComponents, yComponents, small)
	if err != nil {
		return nil, err
	}

	blurHashPreview, err := blurhash.Decode(blurHash, blurHashPreviewSide, blurHashPreviewSide, asEncoded)
	if err != nil {
		return nil, err
	}

	blurHashPreviewURI, err := lqip.PNGDataURI(blurHashPreview)
	if err != nil {
		return nil, err
	}

	thumbHash, err := thumbhash.Encode(small)
	if err != nil {
		return nil, err
	}

	thumbHashPreview, err := thumbhash.Decode(thumbHash)
	if err != nil {
		return nil, err
	}

	thumbHashPreviewURI, err := lqip.PNGDataURI(thumbHashPreview)
	if err != nil {
		return nil, err
	}

	lqipURI, err := lqip.DataURI(small)
	if err != nil {
		return nil, err
	}

	color := colors.Average(small)

	return map[string]any{
		"width":             info.Width,
		"height":            info.Height,
		"format":            string(info.Format),
		"has_alpha":         alpha,
		"color":             fmt.Sprintf("#%02x%02x%02x", color.R, color.G, color.B),
		"blurhash":          blurHash,
		"blurhash_preview":  blurHashPreviewURI,
		"thumbhash":         base64.StdEncoding.EncodeToString(thumbHash),
		"thumbhash_preview": thumbHashPreviewURI,
		"lqip":              lqipURI,
	}, nil
}
