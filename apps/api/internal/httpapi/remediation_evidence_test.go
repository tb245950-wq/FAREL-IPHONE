package httpapi

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"
)

func TestEvidenceValidation(t *testing.T) {
	var pngBody, jpgBody bytes.Buffer
	pic := image.NewRGBA(image.Rect(0, 0, 1, 1))
	pic.Set(0, 0, color.RGBA{R: 1, A: 255})
	if e := png.Encode(&pngBody, pic); e != nil {
		t.Fatal(e)
	}
	if e := jpeg.Encode(&jpgBody, pic, nil); e != nil {
		t.Fatal(e)
	}
	cases := []struct {
		name, mime string
		content    []byte
		valid      bool
	}{
		{"proof.pdf", "application/pdf", []byte("%PDF-1.7\nsynthetic\n%%EOF"), true},
		{"proof.png", "image/png", pngBody.Bytes(), true},
		{"proof.jpg", "image/jpeg", jpgBody.Bytes(), true},
		{"proof.txt", "text/plain", []byte("validated text"), true},
		{"proof.log", "text/plain", []byte("validated log"), true},
		{"proof.json", "application/json", json.RawMessage(`{"status":"ok"}`), true},
		{"proof.html", "text/html", []byte("<script>x</script>"), false},
		{"proof.svg", "image/svg+xml", []byte("<svg/>"), false},
		{"proof.exe", "application/octet-stream", []byte("MZ"), false},
		{"proof.zip", "application/zip", []byte("PK"), false},
		{"proof.log", "text/plain", []byte("<html>script</html>"), false},
		{"proof.png", "image/png", pngBody.Bytes()[:12], false},
		{"proof.json", "application/json", []byte(`{"a":1} trailing`), false},
	}
	for _, tc := range cases {
		_, ok := validEvidence(tc.name, tc.mime, tc.content)
		if ok != tc.valid {
			t.Errorf("%s valid=%v want %v", tc.name, ok, tc.valid)
		}
	}
	if cleanFilename("../../etc/passwd") != "passwd" || cleanFilename("..\\..\\evil.log") != "evil.log" {
		t.Fatal("filename traversal not sanitized")
	}
}
