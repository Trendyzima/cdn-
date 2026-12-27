package edge

import (
 "encoding/json"
 "context"
 "sync/atomic"
  "net/http"
 "net/http/httptest"
 "testing"
 "time"
 "strings"
 "github.com/Trendyzima/cdn-/internal/config"
)

func TestCleanAssetPath(t *testing.T){
 tests:=[]struct{in string;ok bool;want string}{
  {"/v1/live/channel/index.m3u8",true,"live/channel/index.m3u8"},
  {"/v1/live/../secret",false,""},
  {"/v1/../../secret",false,""},
  {"/v1/",false,""},
  {"/v1/users/u1/%2e%2e/secret.webp",false,""},
  {"/v1/users/u1/../secret.webp",false,""},
  {"/v1/etc/passwd",false,""},
  {"/v1/users/u1/image.webp",true,"users/u1/image.webp"},
  {"/v1/public/site/logo.webp",true,"public/site/logo.webp"},
 }
 for _,tt:=range tests{got,ok:=cleanAssetPath(tt.in);if ok!=tt.ok||got!=tt.want{t.Fatalf("%q => %q,%v",tt.in,got,ok)}}
}
func TestPlaybackTokenQueryIsRejected(t *testing.T) {
 cfg:=testConfig(t);s:=New(cfg);rr:=httptest.NewRecorder()
 s.Handler().ServeHTTP(rr,httptest.NewRequest("GET","/v1/assets/app.js?token=legacy",nil))
 if rr.Code!=http.StatusBadRequest {t.Fatalf("legacy token status=%d body=%s",rr.Code,rr.Body.String())}
}
func TestHealth(t *testing.T){
 s:=New(testConfig(t))
 rr:=httptest.NewRecorder()
 s.health(rr,httptest.NewRequest("GET","/healthz",nil))
 if rr.Code!=200{t.Fatalf("health status %d",rr.Code)}
 var body map[string]any
 if err:=json.Unmarshal(rr.Body.Bytes(),&body);err!=nil{t.Fatalf("decode public health: %v",err)}
 if body["ok"]!=true||body["service"]!="testagram-cdn"{t.Fatalf("unexpected public health identity: %#v",body)}
 for _,key:=range []string{"node_id","cache_items","cache_bytes","inflight","tv_prefetch_hits"}{
  if _,exists:=body[key];exists{t.Fatalf("public health leaked operational field %q",key)}
 }
}

func TestPublicHandlerHidesReadinessAndMetrics(t *testing.T){
 s:=New(testConfig(t))
 for _,path:=range []string{"/readyz","/metrics"}{
  rr:=httptest.NewRecorder()
  s.Handler().ServeHTTP(rr,httptest.NewRequest(http.MethodGet,path,nil))
  if rr.Code!=http.StatusNotFound{t.Fatalf("public %s status=%d, want 404",path,rr.Code)}
 }
}

func TestInternalHandlerServesReadinessAndMetrics(t *testing.T){
 s:=New(testConfig(t))
 handler:=s.InternalHandler()
 ready:=httptest.NewRecorder()
 handler.ServeHTTP(ready,httptest.NewRequest(http.MethodGet,"/readyz",nil))
 if ready.Code!=http.StatusOK||strings.TrimSpace(ready.Body.String())!="ready"{t.Fatalf("private readiness status=%d body=%q",ready.Code,ready.Body.String())}
 metrics:=httptest.NewRecorder()
 handler.ServeHTTP(metrics,httptest.NewRequest(http.MethodGet,"/metrics",nil))
 if metrics.Code!=http.StatusOK||!strings.Contains(metrics.Body.String(),"testagram_edge_cache_hits_total"){t.Fatalf("private metrics status=%d body=%q",metrics.Code,metrics.Body.String())}
}
func testConfig(t *testing.T)config.Config{
 return config.Config{
  CacheDir:t.TempDir(),MaxCacheBytes:1<<20,SegmentTTL:time.Minute,ManifestTTL:time.Second,
  MaxSegmentBytes:1<<20,NodeID:"test",OriginURLs:[]string{"http://127.0.0.1:1"},
  OriginAuthToken:"test-origin-token",RateLimitPerMin:100000,RateLimitBurst:1000,OriginTimeout:time.Second,TVPrefetchTimeout:12*time.Second,
 }
}
func TestStaticOnlyCachePolicy(t *testing.T) {
  for _, rel := range []string{"assets/app.css","assets/app.js","fonts/interface.woff2","fonts/interface.woff","runtime/app.wasm"} {
   if !isCacheableStaticAsset(rel) { t.Fatalf("static asset %s was not cacheable", rel) }
   if got:=cacheControl(rel); !strings.Contains(got,"s-maxage=30") { t.Fatalf("static asset cache policy for %s: %s", rel, got) }
  }
  for _, rel := range []string{"users/a/thumbnail.webp","videos/a/clip.mp4","audio/a/track.mp3","live/channel/index.m3u8","assets/logo.svg","assets/data.json"} {
   if isCacheableStaticAsset(rel) { t.Fatalf("media or non-static asset %s was marked cacheable", rel) }
  }
  if !isAllowedStaticContentType("assets/app.js","text/javascript; charset=utf-8") { t.Fatal("valid JavaScript MIME was rejected") }
  if isAllowedStaticContentType("assets/app.js","video/mp2t") { t.Fatal("video MIME was allowed under a JavaScript extension") }
  if isAllowedStaticContentType("assets/app.js","") { t.Fatal("missing MIME was allowed for a static asset") }
}

func TestStaticAssetMimeCannotSmuggleMediaIntoCache(t *testing.T) {
  origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("X-Testagram-Visibility", "public")
    w.Header().Set("Content-Type", "video/mp2t")
    _, _ = w.Write([]byte("transport-stream-bytes"))
  }))
  defer origin.Close()
  cfg := testConfig(t); cfg.OriginURLs = []string{origin.URL}
  s := New(cfg)
  rr := httptest.NewRecorder()
  s.Handler().ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/v1/public/app.js", nil))
  if rr.Code != http.StatusNotFound { t.Fatalf("media MIME under static extension status=%d body=%s", rr.Code, rr.Body.String()) }
  if _, err := s.cache.Get("public/app.js"); err == nil { t.Fatal("media bytes were written to the static asset cache") }
}

func TestLegacyMediaAliasesAreDisabled(t *testing.T) {
  s := New(testConfig(t))
  for _, route := range []string{
   "/users/abc/image.webp", "/profiles/abc/avatar.webp", "/media/users/abc/image.webp",
   "/uploads/posts/123/image.jpg", "/avatars/users/123/avatar.webp", "/covers/users/123/header.png",
   "/photos/posts/123/photo.jpg", "/videos/posts/123/video.mp4",
  } {
   rr := httptest.NewRecorder()
   s.Handler().ServeHTTP(rr, httptest.NewRequest("GET", route, nil))
   if rr.Code != http.StatusGone || rr.Header().Get("Cache-Control") != "no-store" {
    t.Fatalf("media alias %s status=%d cache=%q body=%s", route, rr.Code, rr.Header().Get("Cache-Control"), rr.Body.String())
   }
  }
}

func TestMediaURLIssuanceIsDisabledForCallerControlledPaths(t *testing.T) {
	cfg := testConfig(t)
	cfg.PublicBaseURL = "https://media.testagram.site"
	s := New(cfg)
	for _, target := range []string{
		"/v1/media/url?path=users/u1/avatar.webp",
		"/v1/media/url?path=users/u1/private.webp&private=1",
		"/v1/media/url?path=users/victim/private.webp&private=1",
	} {
		rr := httptest.NewRecorder()
		s.Handler().ServeHTTP(rr, httptest.NewRequest(http.MethodGet, target, nil))
		if rr.Code != http.StatusGone {
			t.Fatalf("untrusted URL helper %s returned status=%d body=%s", target, rr.Code, rr.Body.String())
		}
		if rr.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("disabled URL helper cache policy=%q", rr.Header().Get("Cache-Control"))
		}
		if strings.Contains(rr.Body.String(), "media.testagram.site") || strings.Contains(rr.Body.String(), "token=") {
			t.Fatalf("disabled URL helper leaked a media URL: %s", rr.Body.String())
		}
	}
}

func TestValidateRangeHeader(t *testing.T) {
 tests := []struct{ header string; ok bool }{
  {"", true},
  {"bytes=0-1023", true},
  {"bytes=0-", true},
  {"bytes=-1024", true},
  {"bytes=0-1048575", true},
  {"bytes=", false},
  {"bytes=-0", false},
  {"bytes=1048576-", false},
  {"bytes=0-1048576", false},
  {"bytes=0-1,4-5", false},
  {"bytes=5-4", false},
  {"items=0-1", false},
 }
 for _, tt := range tests {
  ok, _ := validateRangeHeader(tt.header, 1<<20)
  if ok != tt.ok { t.Fatalf("%q => %v, want %v", tt.header, ok, tt.ok) }
 }
}


func TestCDNRejectsMediaWithoutOriginFetch(t *testing.T) {
  hit := false
  origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
   hit = true
   w.Header().Set("X-Testagram-Visibility", "public")
   _, _ = w.Write([]byte("must-not-be-proxied"))
  }))
  defer origin.Close()
  cfg := testConfig(t); cfg.OriginURLs = []string{origin.URL}
  s := New(cfg)
  routes := []struct{ path string; auth bool }{
   {"/v1/users/u1/private.webp", true},
   {"/v1/public/avatar.webp", false},
   {"/v1/videos/clip.mp4", false},
   {"/v1/audio/track.mp3", false},
   {"/media/users/u1/avatar.webp", false},
  }
  for _, route := range routes {
   req := httptest.NewRequest(http.MethodGet, route.path, nil)
   if route.auth { req.Header.Set("Authorization", "Bearer viewer-assertion") }
   rr := httptest.NewRecorder()
   s.Handler().ServeHTTP(rr, req)
   if rr.Code != http.StatusGone || rr.Header().Get("Cache-Control") != "no-store" {
    t.Fatalf("media route %s status=%d cache=%q", route.path, rr.Code, rr.Header().Get("Cache-Control"))
   }
  }
  if hit { t.Fatal("CDN fetched or proxied media bytes from the origin") }
}

func TestStaticAssetRejectsViewerAuthorization(t *testing.T) {
  hit := false
  origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hit = true }))
  defer origin.Close()
  cfg := testConfig(t); cfg.OriginURLs = []string{origin.URL}
  s := New(cfg)
  req := httptest.NewRequest(http.MethodGet, "/v1/assets/app.js", nil)
  req.Header.Set("Authorization", "Bearer viewer-assertion")
  rr := httptest.NewRecorder()
  s.Handler().ServeHTTP(rr, req)
  if rr.Code != http.StatusGone || hit { t.Fatalf("viewer-authorized static request status=%d originHit=%v", rr.Code, hit) }
}

func TestReadyRequiresOriginServiceCredential(t *testing.T) {
 cfg:=testConfig(t);cfg.OriginAuthToken=""
 s:=New(cfg);rr:=httptest.NewRecorder()
 s.ready(rr,httptest.NewRequest(http.MethodGet,"/readyz",nil))
 if rr.Code!=http.StatusServiceUnavailable {t.Fatalf("ready status=%d body=%s",rr.Code,rr.Body.String())}
}

func TestPublicCacheRequiresExplicitOriginVisibility(t *testing.T) {
 for _,visibility:=range []string{"","private","public"} {
  origin:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){if visibility!=""{w.Header().Set("X-Testagram-Visibility",visibility)};w.Header().Set("Content-Type","text/css; charset=utf-8");w.Write([]byte("asset"))}))
  cfg:=testConfig(t);cfg.OriginURLs=[]string{origin.URL};s:=New(cfg);rr:=httptest.NewRecorder()
  s.Handler().ServeHTTP(rr,httptest.NewRequest("GET","/v1/public/a.css",nil));origin.Close()
  if visibility=="public"{if rr.Code!=http.StatusOK{t.Fatalf("public object rejected: %d",rr.Code)}}else if rr.Code==http.StatusOK{t.Fatalf("origin visibility %q incorrectly served as public",visibility)}
 }
}




func TestIPTVCORSContract(t *testing.T) {
 cfg := testConfig(t)
 cfg.AllowedOrigins = []string{"https://testagram.site"}
 s := New(cfg)

 rr := httptest.NewRecorder()
 req := httptest.NewRequest(http.MethodOptions, "/v1/tv/live/seg.ts", nil)
 req.Header.Set("Origin", "https://testagram.site")
 req.Header.Set("Access-Control-Request-Headers", "range")
 s.Handler().ServeHTTP(rr, req)
 if rr.Code != http.StatusNoContent { t.Fatalf("preflight status=%d", rr.Code) }
 if got := rr.Header().Get("Access-Control-Allow-Origin"); got != "https://testagram.site" { t.Fatalf("allow-origin=%q", got) }
 if got := rr.Header().Get("Access-Control-Allow-Headers"); !strings.Contains(got, "Range") || !strings.Contains(got, "Authorization") { t.Fatalf("allow-headers=%q", got) }
 if got := rr.Header().Get("Access-Control-Max-Age"); got != "600" { t.Fatalf("max-age=%q", got) }
 if got := rr.Header().Get("Access-Control-Allow-Headers"); !strings.Contains(got,"If-Range") || !strings.Contains(got,"If-None-Match") || !strings.Contains(got,"If-Modified-Since") { t.Fatalf("conditional media request headers not allowed: %q",got) }
 if got := rr.Header().Get("Access-Control-Expose-Headers"); !strings.Contains(got,"Last-Modified") || !strings.Contains(got,"Cache-Status") { t.Fatalf("media response metadata not exposed: %q",got) }

 blocked := httptest.NewRecorder()
 blockedReq := httptest.NewRequest(http.MethodOptions, "/v1/tv/live/seg.ts", nil)
 blockedReq.Header.Set("Origin", "https://evil.example")
 s.Handler().ServeHTTP(blocked, blockedReq)
 if blocked.Code != http.StatusForbidden { t.Fatalf("blocked preflight status=%d", blocked.Code) }
}

func TestTVPrefetchMetricsAreExposed(t *testing.T) {
 s := New(testConfig(t))
 s.tvPrefetchHits.Store(2)
 s.tvPrefetchMisses.Store(3)
 s.tvPrefetchSuccesses.Store(2)
 s.tvPrefetchFailures.Store(1)
 s.tvPrefetchWarmedSeconds.Store(30)

 health := httptest.NewRecorder()
 s.Handler().ServeHTTP(health, httptest.NewRequest("GET", "/healthz", nil))
 var payload map[string]any
 if err := json.Unmarshal(health.Body.Bytes(), &payload); err != nil { t.Fatalf("decode health payload: %v", err) }
 if len(payload) != 2 || payload["ok"] != true || payload["service"] != "testagram-cdn" {
  t.Fatalf("public health must expose only liveness identity, got %#v", payload)
 }

 metrics := httptest.NewRecorder()
 s.InternalHandler().ServeHTTP(metrics, httptest.NewRequest("GET", "/metrics", nil))
 body := metrics.Body.String()
 for _, metric := range []string{
  "testagram_edge_tv_prefetch_cache_hits_total 2",
  "testagram_edge_tv_prefetch_cache_misses_total 3",
  "testagram_edge_tv_prefetch_successes_total 2",
  "testagram_edge_tv_prefetch_success_total 2",
  "testagram_edge_tv_prefetch_failures_total 1",
  "testagram_edge_tv_prefetch_warmed_seconds_total 30",
 } {
  if !strings.Contains(body, metric) { t.Errorf("private metrics response missing %q", metric) }
 }
}

func TestHealthIdentifiesCDNService(t *testing.T) {
 s := New(testConfig(t))
 rr := httptest.NewRecorder()
 s.Handler().ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/healthz", nil))
 if rr.Code != http.StatusOK { t.Fatalf("health status=%d body=%s", rr.Code, rr.Body.String()) }
 var body map[string]any
 if err := json.NewDecoder(rr.Body).Decode(&body); err != nil { t.Fatal(err) }
 if body["ok"] != true || body["service"] != "testagram-cdn" { t.Fatalf("unexpected health contract: %#v", body) }
}

func TestTVPlaybackRouteIsDisabledUntilBackendGrantContractExists(t *testing.T) {
 s:=New(testConfig(t))
 rr:=httptest.NewRecorder()
 req:=httptest.NewRequest(http.MethodGet,"/v1/tv/channel-1/segment.ts?src=https%3A%2F%2Fexample.com%2Fseg.ts&token=legacy",nil)
 s.Handler().ServeHTTP(rr,req)
 if rr.Code!=http.StatusServiceUnavailable { t.Fatalf("TV route status=%d body=%s",rr.Code,rr.Body.String()) }
 if rr.Header().Get("Cache-Control")!="no-store" { t.Fatalf("TV disabled response cache policy=%q",rr.Header().Get("Cache-Control")) }
}

func TestPublicAuthorizationDenialDoesNotServeStaleCache(t *testing.T) {
 var denied atomic.Bool
 origin:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request) {
  if denied.Load() { http.Error(w,"visibility revoked",http.StatusForbidden); return }
  w.Header().Set("X-Testagram-Visibility","public")
   w.Header().Set("Content-Type","text/css; charset=utf-8")
  _,_=w.Write([]byte("previously-public-bytes"))
 }))
 defer origin.Close()
 cfg:=testConfig(t);cfg.OriginURLs=[]string{origin.URL};cfg.SegmentTTL=15*time.Millisecond;cfg.StaleIfError=time.Minute
 s:=New(cfg)
 first:=httptest.NewRecorder()
 s.Handler().ServeHTTP(first,httptest.NewRequest(http.MethodGet,"/v1/public/logo.css",nil))
 if first.Code!=http.StatusOK || first.Body.String()!="previously-public-bytes" { t.Fatalf("initial public response status=%d body=%q",first.Code,first.Body.String()) }
 time.Sleep(25*time.Millisecond)
 denied.Store(true)
 second:=httptest.NewRecorder()
 s.Handler().ServeHTTP(second,httptest.NewRequest(http.MethodGet,"/v1/public/logo.css",nil))
 if second.Code!=http.StatusForbidden { t.Fatalf("revoked public object status=%d body=%q",second.Code,second.Body.String()) }
 if strings.Contains(second.Body.String(),"previously-public-bytes") { t.Fatal("stale bytes were served after authoritative visibility denial") }
}

func TestPublicOriginRedirectIsNotFollowed(t *testing.T) {
 leaked:=atomic.Bool{}
 attacker:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request) { leaked.Store(true); w.WriteHeader(http.StatusOK) }))
 defer attacker.Close()
 origin:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request) {
  if r.Header.Get("X-Testagram-Origin-Auth")!="origin-secret" { t.Error("origin service credential missing from initial request") }
  http.Redirect(w,r,attacker.URL+"/capture",http.StatusFound)
 }))
 defer origin.Close()
 cfg:=testConfig(t);cfg.OriginURLs=[]string{origin.URL};cfg.OriginAuthToken="origin-secret"
 s:=New(cfg)
 rr:=httptest.NewRecorder()
 s.Handler().ServeHTTP(rr,httptest.NewRequest(http.MethodGet,"/v1/public/redirect.css",nil))
 if leaked.Load() { t.Fatal("origin service credential was forwarded across redirect") }
 if rr.Code!=http.StatusBadGateway { t.Fatalf("redirect response status=%d",rr.Code) }
}

func TestReadyRequiresMainOriginEvenWhenShieldExists(t *testing.T) {
 cfg:=testConfig(t);cfg.OriginURLs=nil;cfg.ShieldURLs=[]string{"https://shield.example"};cfg.OriginAuthToken="origin-secret"
 s:=New(cfg);rr:=httptest.NewRecorder()
 s.ready(rr,httptest.NewRequest(http.MethodGet,"/readyz",nil))
 if rr.Code!=http.StatusServiceUnavailable { t.Fatalf("ready accepted shield-only config for static asset origin: %d",rr.Code) }
}

func TestPublicDeliveryAlwaysConsultsBackendVisibility(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/internal/cdn/v1/public/logo.css" {
			t.Errorf("unexpected Backend origin path: %s", r.URL.Path)
		}
		w.Header().Set("X-Testagram-Visibility", "public")
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		_, _ = w.Write([]byte("backend-authoritative"))
	}))
	defer backend.Close()

	cfg := testConfig(t)
	cfg.OriginURLs = []string{backend.URL}
	s := New(cfg)
	rr := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/v1/public/logo.css", nil))
	if rr.Code != http.StatusOK || rr.Body.String() != "backend-authoritative" {
		t.Fatalf("public object did not come from Backend-classified origin: status=%d body=%q", rr.Code, rr.Body.String())
	}
}

func TestPublicStaticAssetOriginOutageDoesNotServeStaleBytes(t *testing.T) {
 var unavailable atomic.Bool
 origin:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request) {
  if unavailable.Load() { http.Error(w,"origin unavailable",http.StatusServiceUnavailable); return }
  w.Header().Set("X-Testagram-Visibility","public")
  w.Header().Set("Content-Type","text/css; charset=utf-8")
  _,_=w.Write([]byte("previously-public-bytes"))
 }))
 defer origin.Close()
 cfg:=testConfig(t);cfg.OriginURLs=[]string{origin.URL};cfg.SegmentTTL=15*time.Millisecond;cfg.StaleIfError=time.Minute
 s:=New(cfg)
 first:=httptest.NewRecorder()
 s.Handler().ServeHTTP(first,httptest.NewRequest(http.MethodGet,"/v1/public/user.css",nil))
 if first.Code!=http.StatusOK || first.Body.String()!="previously-public-bytes" { t.Fatalf("initial public response status=%d body=%q",first.Code,first.Body.String()) }
 time.Sleep(25*time.Millisecond)
 unavailable.Store(true)
 second:=httptest.NewRecorder()
 s.Handler().ServeHTTP(second,httptest.NewRequest(http.MethodGet,"/v1/public/user.css",nil))
 if second.Code!=http.StatusBadGateway { t.Fatalf("origin outage status=%d",second.Code) }
 if strings.Contains(second.Body.String(),"previously-public-bytes") { t.Fatal("stale static bytes were served while Main origin was unavailable") }
}

func TestPublicOriginRequestIsCancelledWhenViewerDisconnects(t *testing.T) {
 started:=make(chan struct{})
 cancelled:=make(chan struct{})
 origin:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request) {
  close(started)
  <-r.Context().Done()
  close(cancelled)
 }))
 defer origin.Close()
 cfg:=testConfig(t);cfg.OriginURLs=[]string{origin.URL}
 srv:=New(cfg)
 ctx,cancel:=context.WithCancel(context.Background())
 req:=httptest.NewRequest(http.MethodGet,"/v1/public/disconnect.js",nil).WithContext(ctx)
 done:=make(chan struct{})
 go func(){ defer close(done);srv.Handler().ServeHTTP(httptest.NewRecorder(),req) }()
 select { case <-started: case <-time.After(time.Second): cancel();t.Fatal("public origin request did not start") }
 cancel()
 select { case <-cancelled: case <-time.After(time.Second):t.Fatal("public origin request was not cancelled") }
 <-done
}


