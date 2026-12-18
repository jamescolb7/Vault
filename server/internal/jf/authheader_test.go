package jf

import "testing"

func TestParseAuthHeader(t *testing.T) {
	cases := []struct {
		in   string
		ok   bool
		want AuthInfo
	}{
		{
			in:   `MediaBrowser Client="Wholphin", Device="NVIDIA SHIELD", DeviceId="abc123", Version="0.3.1", Token="tok"`,
			ok:   true,
			want: AuthInfo{Client: "Wholphin", Device: "NVIDIA SHIELD", DeviceID: "abc123", Version: "0.3.1", Token: "tok"},
		},
		{
			in:   `Emby Client="Jellyfin%20Web", Device="Firefox", DeviceId="x,y", Version="10.11.0"`,
			ok:   true,
			want: AuthInfo{Client: "Jellyfin Web", Device: "Firefox", DeviceID: "x,y", Version: "10.11.0"},
		},
		{
			in:   `MediaBrowser client=curl,deviceid=1, token=abc`,
			ok:   true,
			want: AuthInfo{Client: "curl", DeviceID: "1", Token: "abc"},
		},
		{in: `Bearer abc`, ok: false},
		{in: ``, ok: false},
	}
	for _, tc := range cases {
		got, ok := ParseAuthHeader(tc.in)
		if ok != tc.ok || got != tc.want {
			t.Errorf("ParseAuthHeader(%q) = %+v, %v; want %+v, %v", tc.in, got, ok, tc.want, tc.ok)
		}
	}
}
