package compat

import (
	"errors"
	"net"
	"net/url"
	"strings"
)

var (
	ErrInvalidURL       = errors.New("invalid Blogger media URL")
	ErrUntrustedHost    = errors.New("media host is not an approved Blogger host")
	ErrUnsafeURL        = errors.New("media URL must be an absolute HTTPS URL without credentials or fragments")
	ErrInvalidPlayerURL = errors.New("Blogger video player URL is missing its opaque token")
)

// BloggerReference describes a validated provider-owned URL. OriginalURL is
// deliberately byte-for-byte identical to the submitted URL: callers must not
// rewrite query parameters, strip player tokens, or substitute a CDN URL.
type BloggerReference struct {
	OriginalURL string
	Host        string
	Player      bool
	Cacheable   bool
}

// ValidateBloggerMediaURL validates a public Blogger media reference without
// fetching it, redirecting it, proxying bytes, or changing its identity.
// Private/follower-only media must be rejected by Main before this function is
// called; a public URL is not an authorization grant.
func ValidateBloggerMediaURL(raw string) (BloggerReference, error) {
	if raw == "" || strings.TrimSpace(raw) != raw {
		return BloggerReference{}, ErrInvalidURL
	}
	u, err := url.Parse(raw)
	if err != nil || !u.IsAbs() || !strings.EqualFold(u.Scheme, "https") ||
		u.Opaque != "" || u.User != nil || u.Fragment != "" {
		return BloggerReference{}, ErrUnsafeURL
	}

	host := strings.ToLower(u.Hostname())
	if host == "" || net.ParseIP(host) != nil {
		return BloggerReference{}, ErrUntrustedHost
	}
	if port := u.Port(); port != "" && port != "443" {
		return BloggerReference{}, ErrUnsafeURL
	}
	if strings.HasSuffix(host, ".") {
		return BloggerReference{}, ErrUntrustedHost
	}
	if !approvedBloggerHost(host) {
		return BloggerReference{}, ErrUntrustedHost
	}

	player := host == "www.blogger.com" && u.EscapedPath() == "/video.g"
	if host == "www.blogger.com" && !player {
		return BloggerReference{}, ErrUntrustedHost
	}
	if player && strings.TrimSpace(u.Query().Get("token")) == "" {
		return BloggerReference{}, ErrInvalidPlayerURL
	}
	if !player && u.Path == "" {
		return BloggerReference{}, ErrInvalidURL
	}

	return BloggerReference{
		OriginalURL: raw,
		Host:        host,
		Player:      player,
		Cacheable:   !player,
	}, nil
}

func approvedBloggerHost(host string) bool {
	switch host {
	case "blogger.googleusercontent.com",
		"bp.blogspot.com",
		"lh3.googleusercontent.com",
		"lh4.googleusercontent.com",
		"lh5.googleusercontent.com",
		"lh6.googleusercontent.com",
		"www.blogger.com":
		return true
	}
	for _, suffix := range []string{".blogspot.com", ".blogspot.co.uk", ".bp.blogspot.com"} {
		if strings.HasSuffix(host, suffix) && len(host) > len(suffix) {
			return true
		}
	}
	return false
}

// ValidateFederatedBloggerAttachment checks that an ActivityPub attachment
// retains the same verified Blogger URL and source attribution. It does not
// fetch remote media or synthesize a contentUrl.
func ValidateFederatedBloggerAttachment(mediaURL, attributedTo string) (BloggerReference, error) {
	ref, err := ValidateBloggerMediaURL(mediaURL)
	if err != nil {
		return BloggerReference{}, err
	}
	actor, err := url.Parse(attributedTo)
	if err != nil || !actor.IsAbs() || !strings.EqualFold(actor.Scheme, "https") ||
		actor.Hostname() == "" || actor.User != nil || actor.Fragment != "" {
		return BloggerReference{}, ErrInvalidURL
	}
	actorHost := strings.ToLower(actor.Hostname())
	if actorHost == "" || strings.HasSuffix(actorHost, ".") || net.ParseIP(actorHost) != nil ||
		actorHost == "localhost" || strings.HasSuffix(actorHost, ".localhost") ||
		strings.HasSuffix(actorHost, ".local") || strings.HasSuffix(actorHost, ".internal") ||
		strings.HasSuffix(actorHost, ".test") || strings.HasSuffix(actorHost, ".invalid") ||
		strings.HasSuffix(actorHost, ".onion") || !strings.Contains(actorHost, ".") {
		return BloggerReference{}, ErrInvalidURL
	}
	// Only the HTTPS default port is valid. A malformed or non-default
	// explicit port must not be accepted as an actor origin.
	if port := actor.Port(); port != "" && port != "443" {
		return BloggerReference{}, ErrInvalidURL
	}
	return ref, nil
}
