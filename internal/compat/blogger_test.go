package compat

import (
	"errors"
	"testing"
)

func TestValidateBloggerMediaURLPreservesCanonicalReference(t *testing.T) {
	cases := []struct {
		name string
		raw string
		player bool
		cacheable bool
	}{
		{"blogger image", "https://blogger.googleusercontent.com/img/b/R29vZ2xl/AVvXsE1/image.webp?authuser=0&sz=w1200", false, true},
		{"blogspot media", "https://1.bp.blogspot.com/-abc/photo.jpg", false, true},
		{"regional blogspot", "https://member.blogspot.co.uk/media/video.mp4", false, true},
		{"opaque Blogger player", "https://www.blogger.com/video.g?token=opaque%2Bvalue%3D%3D&foo=bar", true, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ValidateBloggerMediaURL(tc.raw)
			if err != nil { t.Fatalf("unexpected validation error: %v", err) }
			if got.OriginalURL != tc.raw { t.Fatalf("URL was rewritten: got %q want %q", got.OriginalURL, tc.raw) }
			if got.Player != tc.player || got.Cacheable != tc.cacheable { t.Fatalf("unexpected classification: %+v", got) }
		})
	}
}

func TestValidateBloggerMediaURLRejectsUnsafeAndLookalikeHosts(t *testing.T) {
	cases := []string{
		"http://blogger.googleusercontent.com/image.jpg",
		"https://blogger.googleusercontent.com.evil.example/image.jpg",
		"https://evilblogspot.com/image.jpg",
		"https://blogger.googleusercontent.com./image.jpg",
		"https://user:pass@blogger.googleusercontent.com/image.jpg",
		"https://blogger.googleusercontent.com:8443/image.jpg",
		"https://127.0.0.1/image.jpg",
		"https://www.blogger.com/video.g",
		"https://www.blogger.com/video.g?token=%20",
		"https://www.blogger.com/not-video.g?token=abc",
		"https://blogger.googleusercontent.com/image.jpg#fragment",
	}
	for _, raw := range cases {
		if _, err := ValidateBloggerMediaURL(raw); err == nil {
			t.Errorf("unsafe URL accepted: %q", raw)
		}
	}
}

func TestValidateBloggerMediaURLErrorClasses(t *testing.T) {
	if _, err := ValidateBloggerMediaURL("https://example.com/image.jpg"); !errors.Is(err, ErrUntrustedHost) {
		t.Fatalf("untrusted host error=%v", err)
	}
	if _, err := ValidateBloggerMediaURL("https://www.blogger.com/video.g"); !errors.Is(err, ErrInvalidPlayerURL) {
		t.Fatalf("missing player token error=%v", err)
	}
}

func TestFederatedAttachmentRetainsBloggerURLAndActorAttribution(t *testing.T) {
	raw := "https://www.blogger.com/video.g?token=opaque%2Bvalue%3D%3D"
	ref, err := ValidateFederatedBloggerAttachment(raw, "https://blueski.top/@alice")
	if err != nil { t.Fatal(err) }
	if ref.OriginalURL != raw || !ref.Player || ref.Cacheable {
		t.Fatalf("federated player reference was changed or marked cacheable: %+v", ref)
	}
	if _, err := ValidateFederatedBloggerAttachment(raw, "http://blueski.top/@alice"); err == nil {
		t.Fatal("insecure actor attribution accepted")
	}
	if _, err := ValidateFederatedBloggerAttachment(raw, "https://user@blueski.top/@alice"); err == nil {
		t.Fatal("actor URL with credentials accepted")
	}
	for _, actor := range []string{
		"https://blueski.top:8443/@alice",
		"https://blueski.top:80/@alice",
		"https://blueski.top:abc/@alice",
	} {
		if _, err := ValidateFederatedBloggerAttachment(raw, actor); err == nil {
			t.Errorf("actor URL with non-default or malformed port accepted: %q", actor)
		}
	}
\tfor _, actor := range []string{
\t\t"https://127.0.0.1/@alice",
\t\t"https://[::1]/@alice",
\t\t"https://localhost/@alice",
\t\t"https://metadata.google.internal/@alice",
\t\t"https://example.local/@alice",
\t\t"https://example.test/@alice",
\t\t"https://example.invalid/@alice",
\t\t"https://example.onion/@alice",
\t\t"https://example.com./@alice",
\t\t"https://singlelabel/@alice",
\t} {
\t\tif _, err := ValidateFederatedBloggerAttachment(raw, actor); err == nil {
\t\t\tt.Errorf("private, reserved or malformed actor host accepted: %q", actor)
\t\t}
\t}
	if _, err := ValidateFederatedBloggerAttachment(raw, "https://blueski.top:443/@alice"); err != nil {
		t.Fatalf("explicit default HTTPS port should be accepted: %v", err)
	}
}
