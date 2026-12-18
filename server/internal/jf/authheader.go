package jf

import (
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
)

// AuthInfo is the data Jellyfin clients send in their authorization header:
//
//	Authorization: MediaBrowser Client="Wholphin", Device="Shield", DeviceId="abc", Version="1.0", Token="..."
type AuthInfo struct {
	Client   string
	Device   string
	DeviceID string
	Version  string
	Token    string
}

// ParseAuthHeader parses a MediaBrowser/Emby authorization header value. It
// returns false if the value doesn't use one of those schemes.
func ParseAuthHeader(value string) (AuthInfo, bool) {
	value = strings.TrimSpace(value)
	scheme, rest, _ := strings.Cut(value, " ")
	switch strings.ToLower(scheme) {
	case "mediabrowser", "emby":
	default:
		return AuthInfo{}, false
	}

	var info AuthInfo
	for key, val := range parseParams(rest) {
		switch strings.ToLower(key) {
		case "client":
			info.Client = val
		case "device":
			info.Device = val
		case "deviceid":
			info.DeviceID = val
		case "version":
			info.Version = val
		case "token":
			info.Token = val
		}
	}
	return info, true
}

// parseParams parses `key="value", key2=value2` pairs. Quoted values may
// contain commas. Values are percent-decoded, as clients may encode them.
func parseParams(s string) map[string]string {
	out := map[string]string{}
	for len(s) > 0 {
		s = strings.TrimLeft(s, " ,")
		eq := strings.IndexByte(s, '=')
		if eq < 0 {
			break
		}
		key := strings.TrimSpace(s[:eq])
		s = strings.TrimLeft(s[eq+1:], " ")

		var val string
		if strings.HasPrefix(s, `"`) {
			end := strings.IndexByte(s[1:], '"')
			if end < 0 {
				val, s = s[1:], ""
			} else {
				val, s = s[1:end+1], s[end+2:]
			}
		} else {
			end := strings.IndexByte(s, ',')
			if end < 0 {
				val, s = s, ""
			} else {
				val, s = s[:end], s[end:]
			}
			val = strings.TrimSpace(val)
		}
		if dec, err := url.PathUnescape(val); err == nil {
			val = dec
		}
		if key != "" {
			out[key] = val
		}
	}
	return out
}

// requestAuthInfo collects device info and token from wherever a Jellyfin
// client may have put them.
func requestAuthInfo(c *gin.Context) AuthInfo {
	var info AuthInfo
	for _, h := range []string{"Authorization", "X-Emby-Authorization"} {
		if parsed, ok := ParseAuthHeader(c.GetHeader(h)); ok {
			info = parsed
			break
		}
	}
	if info.Token == "" {
		for _, h := range []string{"X-Emby-Token", "X-MediaBrowser-Token"} {
			if v := c.GetHeader(h); v != "" {
				info.Token = v
				break
			}
		}
	}
	if info.Token == "" {
		info.Token = query(c, "api_key")
	}
	if info.Token == "" {
		info.Token = query(c, "ApiKey")
	}
	return info
}

func tokenFromRequest(c *gin.Context) string { return requestAuthInfo(c).Token }

// query looks up a query parameter case-insensitively, as ASP.NET does.
func query(c *gin.Context, name string) string {
	if v := c.Query(name); v != "" {
		return v
	}
	for k, vs := range c.Request.URL.Query() {
		if strings.EqualFold(k, name) && len(vs) > 0 {
			return vs[0]
		}
	}
	return ""
}
