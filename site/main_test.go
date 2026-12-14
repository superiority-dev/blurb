//go:build js && wasm

package main

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"image"
	"os"
	"strings"
	"testing"

	"github.com/superiority-dev/blurb/internal/config"
	"github.com/superiority-dev/blurb/internal/testenv"
	"github.com/superiority-dev/blurb/internal/testimage"
)

// TestDefaults requires maxPixels, xComponents and yComponents to equal the
// service's defaults.
func TestDefaults(t *testing.T) {
	cfg, err := config.Load(testenv.Lookup("BLURB_ALLOWED_HOSTS", "a.example"))
	if err != nil {
		t.Fatal(err)
	}

	if cfg.MaxPixels != maxPixels || cfg.XComponents != xComponents || cfg.YComponents != yComponents {
		t.Errorf("service defaults %d pixels, %dx%d components; the page has %d, %dx%d",
			cfg.MaxPixels, cfg.XComponents, cfg.YComponents, maxPixels, xComponents, yComponents)
	}
}

// TestHashMatchesService requires hash to give each sample image the BlurHash,
// ThumbHash, LQIP, color, size, format and alpha that the /hash endpoint
// answered with, as kept in testdata.
func TestHashMatchesService(t *testing.T) {
	answers, err := os.ReadDir("testdata")
	if err != nil {
		t.Fatal(err)
	}

	for _, answer := range answers {
		name := strings.TrimSuffix(answer.Name(), ".json")

		data, err := os.ReadFile("images/" + name)
		if err != nil {
			t.Fatal(err)
		}

		res, err := hash(data)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}

		resJSON, err := json.Marshal(res)
		if err != nil {
			t.Fatal(err)
		}

		var got, want serviceResponse
		if err := json.Unmarshal(resJSON, &got); err != nil {
			t.Fatal(err)
		}

		wantJSON, err := os.ReadFile("testdata/" + answer.Name())
		if err != nil {
			t.Fatal(err)
		}

		if err := json.Unmarshal(wantJSON, &want); err != nil {
			t.Fatal(err)
		}

		if got != want {
			t.Errorf("%s:\n got %+v\nwant %+v", name, got, want)
		}
	}
}

// TestHashTooManyPixels requires an image of exactly the default pixel limit
// to pass the pixel check and one with a row more to be refused.
func TestHashTooManyPixels(t *testing.T) {
	cases := []struct {
		name          string
		width, height uint32
		refused       bool
	}{
		{name: "at the limit", width: 10_000, height: 5_000, refused: false},
		{name: "a row over the limit", width: 10_000, height: 5_001, refused: true},
	}

	onePixel := testimage.EncodePNG(t, image.NewRGBA(image.Rect(0, 0, 1, 1)))

	for _, tc := range cases {
		size := binary.BigEndian.AppendUint32(binary.BigEndian.AppendUint32(nil, tc.width), tc.height)

		if _, err := hash(testimage.PNGWithIHDR(onePixel, 0, size...)); errors.Is(err, errTooManyPixels) != tc.refused {
			t.Errorf("%s: got %v, want refused %t", tc.name, err, tc.refused)
		}
	}
}

// serviceResponse holds the fields of a /hash response that hash also returns.
type serviceResponse struct {
	BlurHash  string `json:"blurhash"`
	ThumbHash string `json:"thumbhash"`
	LQIP      string `json:"lqip"`
	Width     int    `json:"width"`
	Height    int    `json:"height"`
	Format    string `json:"format"`
	HasAlpha  bool   `json:"has_alpha"`
	Color     string `json:"color"`
}
