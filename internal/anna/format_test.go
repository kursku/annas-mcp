package anna

import (
	"bytes"
	"testing"
)

func TestDetectBookFormat(t *testing.T) {
	mobi := append(bytes.Repeat([]byte{0}, 60), []byte("BOOKMOBI")...)
	cases := map[string][]byte{
		"pdf":  []byte("%PDF-1.7\n"),
		"epub": []byte("PK\x03\x04\x14\x00\x00\x00\x00\x00mimetypeapplication/epub+zip"),
		"zip":  []byte("PK\x03\x04\x14\x00 other"),
		"mobi": mobi,
		"djvu": []byte("AT&TFORM\x00\x00"),
		"fb2":  []byte(`<?xml version="1.0"?><FictionBook xmlns="x">`),
		"rar":  []byte("Rar!\x1a\x07"),
		"":     []byte("<html>"),
	}
	for want, head := range cases {
		if got := detectBookFormat(head); got != want {
			t.Errorf("detectBookFormat(%q) = %q, want %q", head[:min(len(head), 12)], got, want)
		}
	}
	if got := detectBookFormat(nil); got != "" {
		t.Errorf("empty head = %q, want \"\"", got)
	}
}

func TestResolveBookFormat(t *testing.T) {
	epub := []byte("PK\x03\x04\x14\x00\x00\x00\x00\x00mimetypeapplication/epub+zip")
	docx := []byte("PK\x03\x04\x14\x00[Content_Types].xml")
	mobi := append(bytes.Repeat([]byte{0}, 60), []byte("BOOKMOBI")...)
	cases := []struct {
		name, requested, want string
		head                  []byte
	}{
		{"specific signature wins", "pdf", "epub", epub},
		{"pdf detected over epub request", "epub", "pdf", []byte("%PDF-1.4")},
		{"generic zip keeps docx request", "docx", "docx", docx},
		{"generic zip replaces contradicted pdf", "pdf", "zip", docx},
		{"mobi signature keeps azw3 request", "azw3", "azw3", mobi},
		{"unknown keeps request", "txt", "txt", []byte("plain text")},
		{"unknown and no request", "", "bin", []byte("plain text")},
	}
	for _, c := range cases {
		got, err := resolveBookFormat(c.head, c.requested)
		if err != nil || got != c.want {
			t.Errorf("%s: got (%q, %v), want %q", c.name, got, err, c.want)
		}
	}
}

func TestResolveBookFormatRejectsNonBooks(t *testing.T) {
	for name, head := range map[string][]byte{
		"html":     []byte("\n  <!DOCTYPE html><html><title>captcha</title>"),
		"bare tag": []byte("<HTML><body>quota exceeded"),
		"empty":    nil,
		"blank":    []byte(" \n\t"),
	} {
		if _, err := resolveBookFormat(head, "pdf"); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}
