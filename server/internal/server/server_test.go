package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"

	"vault-server/internal/db"
)

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	gin.SetMode(gin.TestMode)
	database, err := db.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if sqlDB, err := database.DB(); err == nil {
			sqlDB.Close()
		}
	})
	s, err := New(database)
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(s.Handler())
	t.Cleanup(ts.Close)
	return ts
}

type client struct {
	t    *testing.T
	base string
	http *http.Client
}

func newClient(t *testing.T, base string) *client {
	jar, _ := cookiejar.New(nil)
	return &client{t: t, base: base, http: &http.Client{Jar: jar}}
}

func (c *client) do(method, path string, body any, headers map[string]string, out any) int {
	c.t.Helper()
	var buf bytes.Buffer
	if body != nil {
		json.NewEncoder(&buf).Encode(body)
	}
	req, _ := http.NewRequest(method, c.base+path, &buf)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	res, err := c.http.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer res.Body.Close()
	if out != nil {
		json.NewDecoder(res.Body).Decode(out)
	}
	return res.StatusCode
}

type status struct {
	Onboarded  bool   `json:"onboarded"`
	HasAdmin   bool   `json:"hasAdmin"`
	ServerName string `json:"serverName"`
}

func TestWebAuthAndOnboarding(t *testing.T) {
	ts := newTestServer(t)
	c := newClient(t, ts.URL)

	var st status
	if c.do("GET", "/api/system/status", nil, nil, &st); st.Onboarded || st.HasAdmin {
		t.Fatalf("fresh server status: %+v", st)
	}
	if code := c.do("GET", "/api/auth/me", nil, nil, nil); code != 401 {
		t.Fatalf("me before login: %d", code)
	}
	if code := c.do("POST", "/api/onboard/complete", map[string]string{"serverName": "x"}, nil, nil); code != 401 {
		t.Fatalf("complete without session: %d", code)
	}

	admin := map[string]string{"name": "Admin", "email": "Admin@Example.com", "password": "hunter22"}
	if code := c.do("POST", "/api/onboard/admin", map[string]string{"email": "bad", "password": "hunter22"}, nil, nil); code != 400 {
		t.Fatalf("onboard with bad email: %d", code)
	}
	if code := c.do("POST", "/api/onboard/admin", admin, nil, nil); code != 201 {
		t.Fatalf("onboard admin: %d", code)
	}
	// A second admin can't be created, even by someone else.
	other := newClient(t, ts.URL)
	if code := other.do("POST", "/api/onboard/admin", admin, nil, nil); code != 409 {
		t.Fatalf("second onboard admin: %d", code)
	}

	var me struct {
		Email   string `json:"email"`
		IsAdmin bool   `json:"isAdmin"`
	}
	if code := c.do("GET", "/api/auth/me", nil, nil, &me); code != 200 || me.Email != "admin@example.com" || !me.IsAdmin {
		t.Fatalf("me after onboard: %d %+v", code, me)
	}

	if code := c.do("POST", "/api/onboard/complete", map[string]string{"serverName": "Andromeda"}, nil, &st); code != 200 || !st.Onboarded || st.ServerName != "Andromeda" {
		t.Fatalf("complete: %d %+v", code, st)
	}
	if code := c.do("POST", "/api/onboard/complete", map[string]string{"serverName": "Again"}, nil, nil); code != 409 {
		t.Fatalf("complete twice: %d", code)
	}

	if code := c.do("POST", "/api/auth/logout", nil, nil, nil); code != 204 {
		t.Fatalf("logout: %d", code)
	}
	if code := c.do("GET", "/api/auth/me", nil, nil, nil); code != 401 {
		t.Fatalf("me after logout: %d", code)
	}

	if code := c.do("POST", "/api/auth/login", map[string]string{"email": "admin@example.com", "password": "wrong-pass"}, nil, nil); code != 401 {
		t.Fatalf("login wrong password: %d", code)
	}
	if code := c.do("POST", "/api/auth/login", map[string]string{"email": "ADMIN@example.com", "password": "hunter22"}, nil, nil); code != 200 {
		t.Fatalf("login: %d", code)
	}
	if code := c.do("GET", "/api/auth/me", nil, nil, nil); code != 200 {
		t.Fatalf("me after login: %d", code)
	}
	if code := c.do("GET", "/api/nope", nil, nil, nil); code != 404 {
		t.Fatalf("unknown api route: %d", code)
	}
}

func TestJellyfinLoginAndQuickConnect(t *testing.T) {
	ts := newTestServer(t)
	web := newClient(t, ts.URL)
	web.do("POST", "/api/onboard/admin", map[string]string{"name": "Admin", "email": "admin@example.com", "password": "hunter22"}, nil, nil)
	web.do("POST", "/api/onboard/complete", map[string]string{"serverName": "Andromeda"}, nil, nil)

	tv := newClient(t, ts.URL)
	device := map[string]string{
		"Authorization": `MediaBrowser Client="Wholphin", Device="Shield", DeviceId="dev1", Version="1.0"`,
	}

	var info map[string]any
	if code := tv.do("GET", "/jf/System/Info/Public", nil, nil, &info); code != 200 ||
		info["ServerName"] != "Andromeda" || info["StartupWizardCompleted"] != true || info["ProductName"] != "Jellyfin Server" {
		t.Fatalf("public info: %d %v", code, info)
	}

	if code := tv.do("POST", "/jf/Users/AuthenticateByName", map[string]string{"Username": "admin@example.com", "Pw": "nope"}, device, nil); code != 401 {
		t.Fatalf("bad jf login: %d", code)
	}
	var authRes struct {
		AccessToken string
		ServerId    string
		User        struct {
			Id     string
			Policy map[string]any
		}
		SessionInfo struct{ DeviceId, Client string }
	}
	if code := tv.do("POST", "/jf/Users/AuthenticateByName", map[string]string{"Username": "admin@example.com", "Pw": "hunter22"}, device, &authRes); code != 200 || authRes.AccessToken == "" {
		t.Fatalf("jf login: %d %+v", code, authRes)
	}
	if len(authRes.User.Id) != 32 || authRes.User.Policy["IsAdministrator"] != true || authRes.SessionInfo.DeviceId != "dev1" || authRes.SessionInfo.Client != "Wholphin" {
		t.Fatalf("auth result shape: %+v", authRes)
	}

	tok := map[string]string{"X-Emby-Token": authRes.AccessToken}
	if code := tv.do("GET", "/jf/users/me", nil, tok, nil); code != 200 {
		t.Fatalf("users/me lowercase: %d", code)
	}
	if code := tv.do("GET", "/jf/Users/"+authRes.User.Id, nil, tok, nil); code != 200 {
		t.Fatalf("users/{id}: %d", code)
	}
	if code := tv.do("GET", "/jf/Users/Me?api_key="+authRes.AccessToken, nil, nil, nil); code != 200 {
		t.Fatalf("users/me via api_key: %d", code)
	}
	if code := tv.do("GET", "/jf/Users/Me", nil, nil, nil); code != 401 {
		t.Fatalf("users/me without token: %d", code)
	}
	// The cookie session must not authorize /jf, and jf tokens must not
	// authorize /api.
	if code := web.do("GET", "/jf/Users/Me", nil, nil, nil); code != 401 {
		t.Fatalf("cookie on jf: %d", code)
	}
	if code := tv.do("GET", "/jf/Unknown/Route", nil, tok, nil); code != 404 {
		t.Fatalf("unknown jf route: %d", code)
	}

	// Quick Connect: TV initiates, web user approves the code, TV redeems.
	var qc struct {
		Secret, Code  string
		Authenticated bool
	}
	if code := tv.do("POST", "/jf/QuickConnect/Initiate", nil, device, &qc); code != 200 || len(qc.Code) != 6 {
		t.Fatalf("initiate: %d %+v", code, qc)
	}
	if code := tv.do("POST", "/jf/Users/AuthenticateWithQuickConnect", map[string]string{"Secret": qc.Secret}, device, nil); code != 400 {
		t.Fatalf("redeem before authorize: %d", code)
	}
	if code := web.do("POST", "/api/quickconnect/authorize", map[string]string{"code": qc.Code}, nil, nil); code != 204 {
		t.Fatalf("authorize: %d", code)
	}
	if code := tv.do("GET", "/jf/QuickConnect/Connect?Secret="+qc.Secret, nil, device, &qc); code != 200 || !qc.Authenticated {
		t.Fatalf("connect: %d %+v", code, qc)
	}
	var qcAuth struct{ AccessToken string }
	if code := tv.do("POST", "/jf/Users/AuthenticateWithQuickConnect", map[string]string{"Secret": qc.Secret}, device, &qcAuth); code != 200 || qcAuth.AccessToken == "" {
		t.Fatalf("redeem: %d", code)
	}
	// Same device logged in again, so the earlier token was replaced.
	if code := tv.do("GET", "/jf/Users/Me", nil, tok, nil); code != 401 {
		t.Fatalf("old token after re-login on same device: %d", code)
	}

	qcTok := map[string]string{"X-Emby-Token": qcAuth.AccessToken}
	if code := tv.do("POST", "/jf/Sessions/Logout", nil, qcTok, nil); code != 204 {
		t.Fatalf("logout: %d", code)
	}
	if code := tv.do("GET", "/jf/Users/Me", nil, qcTok, nil); code != 401 {
		t.Fatalf("me after logout: %d", code)
	}
}

func TestSPAFallback(t *testing.T) {
	ts := newTestServer(t)
	res, err := http.Get(ts.URL + "/media")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	// dist is empty in tests, so the fallback reports the UI isn't built.
	if res.StatusCode != http.StatusServiceUnavailable && res.StatusCode != http.StatusOK {
		t.Fatalf("spa fallback: %d", res.StatusCode)
	}
}
