package protocol

import (
	"encoding/base64"
	"fmt"
	"net"
	"net/url"
	"strings"
)

// BaseURL validates the public address advertised by a room server.
func BaseURL(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil || !ValidOrigin(u) || (u.Path != "" && u.Path != "/") || u.Fragment != "" {
		return "", fmt.Errorf("oda adresi HTTPS olmalı ve yalnızca sunucu adresini içermeli")
	}
	return strings.TrimSuffix(u.String(), "/"), nil
}

// ValidOrigin reports whether a URL is a supported room server origin.
func ValidOrigin(u *url.URL) bool {
	return u != nil && u.Hostname() != "" && u.User == nil && u.RawQuery == "" && !u.ForceQuery &&
		(u.Scheme == "https" || u.Scheme == "http" && LocalHost(u.Hostname()))
}

// LocalHost reports whether a host refers to this machine's loopback interface.
func LocalHost(host string) bool {
	ip := net.ParseIP(host)
	return strings.EqualFold(host, "localhost") || ip != nil && ip.IsLoopback()
}

// ValidToken reports whether token encodes 32 bytes of room credentials.
func ValidToken(token string) bool {
	decoded, err := base64.RawURLEncoding.DecodeString(token)
	return err == nil && len(decoded) == 32
}
