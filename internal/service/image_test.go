package service

import (
	"bytes"
	"io"
	"testing"
)

type testMultipartFile struct {
	*bytes.Reader
}

func (f testMultipartFile) Close() error {
	return nil
}

func TestDetectContentMimeTypeDetectsPNGAndRewinds(t *testing.T) {
	file := testMultipartFile{bytes.NewReader([]byte{
		0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a,
		0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
	})}

	mimeType, err := detectContentMimeType(file)
	if err != nil {
		t.Fatalf("detectContentMimeType returned error: %v", err)
	}
	if mimeType != "image/png" {
		t.Fatalf("expected image/png, got %q", mimeType)
	}

	pos, err := file.Seek(0, io.SeekCurrent)
	if err != nil {
		t.Fatalf("read seek position: %v", err)
	}
	if pos != 0 {
		t.Fatalf("expected file to be rewound, got position %d", pos)
	}
}

func TestDetectContentMimeTypeDetectsTextAndAllowedTypesRejectIt(t *testing.T) {
	file := testMultipartFile{bytes.NewReader([]byte("plain text, not an image"))}

	mimeType, err := detectContentMimeType(file)
	if err != nil {
		t.Fatalf("detectContentMimeType returned error: %v", err)
	}
	if mimeType != "text/plain; charset=utf-8" {
		t.Fatalf("expected text/plain, got %q", mimeType)
	}
	if NewImageService(nil, nil, "").isAllowedType(mimeType) {
		t.Fatal("plain text should not be allowed")
	}
}

func TestAllowedTypesExcludeSVG(t *testing.T) {
	svc := NewImageService(nil, nil, "")

	if svc.isAllowedType("image/svg+xml") {
		t.Fatal("svg should not be allowed by default")
	}
	if !svc.isAllowedType("image/png") {
		t.Fatal("png should be allowed")
	}
}

func TestSafeImageSortColumn(t *testing.T) {
	if got := safeImageSortColumn("size"); got != "size" {
		t.Fatalf("expected size, got %q", got)
	}
	if got := safeImageSortColumn("created_at; DROP TABLE images"); got != "created_at" {
		t.Fatalf("unsafe sort should fall back to created_at, got %q", got)
	}
}
