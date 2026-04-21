package multimodal

import (
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestParseDataURI_JPEG(t *testing.T) {
	raw := []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10}
	encoded := base64.StdEncoding.EncodeToString(raw)
	uri := "data:image/jpeg;base64," + encoded

	img, err := ParseImageURL(uri)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if img.MimeType != "image/jpeg" {
		t.Errorf("expected image/jpeg, got %s", img.MimeType)
	}
	if len(img.Data) != len(raw) {
		t.Errorf("data length mismatch: %d vs %d", len(img.Data), len(raw))
	}
}

func TestParseDataURI_PNG(t *testing.T) {
	raw := []byte{0x89, 0x50, 0x4E, 0x47}
	encoded := base64.StdEncoding.EncodeToString(raw)
	uri := "data:image/png;base64," + encoded

	img, err := ParseImageURL(uri)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if img.MimeType != "image/png" {
		t.Errorf("expected image/png, got %s", img.MimeType)
	}
}

func TestParseDataURI_UnsupportedMIME(t *testing.T) {
	encoded := base64.StdEncoding.EncodeToString([]byte("test"))
	uri := "data:application/pdf;base64," + encoded

	_, err := ParseImageURL(uri)
	if err == nil {
		t.Error("expected error for unsupported MIME")
	}
}

func TestParseDataURI_InvalidFormat(t *testing.T) {
	_, err := ParseImageURL("data:not-valid")
	if err == nil {
		t.Error("expected error for invalid data URI")
	}
}

func TestFetchRemoteImage(t *testing.T) {
	raw := []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10, 0x4A, 0x46, 0x49, 0x46}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/jpeg")
		w.Write(raw)
	}))
	defer srv.Close()

	img, err := ParseImageURL(srv.URL + "/test.jpg")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if img.MimeType != "image/jpeg" {
		t.Errorf("expected image/jpeg, got %s", img.MimeType)
	}
	if !img.IsURL {
		t.Error("expected IsURL=true")
	}
	if img.Base64 == "" {
		t.Error("expected base64 data")
	}
}

func TestFetchRemoteImage_UnsupportedMIME(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/pdf")
		w.Write([]byte("%PDF-1.4"))
	}))
	defer srv.Close()

	_, err := ParseImageURL(srv.URL + "/test.pdf")
	if err == nil {
		t.Error("expected error for unsupported MIME")
	}
}

func TestUnsupportedScheme(t *testing.T) {
	_, err := ParseImageURL("ftp://example.com/image.jpg")
	if err == nil {
		t.Error("expected error for unsupported scheme")
	}
}

func TestIsAllowedMIME(t *testing.T) {
	tests := []struct {
		mime     string
		expected bool
	}{
		{"image/jpeg", true},
		{"image/png", true},
		{"image/gif", true},
		{"image/webp", true},
		{"application/pdf", false},
		{"text/plain", false},
	}
	for _, tt := range tests {
		if got := IsAllowedMIME(tt.mime); got != tt.expected {
			t.Errorf("IsAllowedMIME(%s) = %v, want %v", tt.mime, got, tt.expected)
		}
	}
}
