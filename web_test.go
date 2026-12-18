package main

import ("encoding/json"; "net/http"; "net/http/httptest"; "strings"; "testing")

func TestWeb(t *testing.T) {
 srv := httptest.NewServer(handler()); defer srv.Close()
 resp, err := http.Get(srv.URL + "/api/health"); if err != nil { t.Fatal(err) }
 var health map[string]any; json.NewDecoder(resp.Body).Decode(&health)
 if health["agente"] != "ara1784" || health["porta"] != float64(17840) { t.Fatalf("%v", health) }
 resp, _ = http.Get(srv.URL + "/api/demo")
 var demo Result; json.NewDecoder(resp.Body).Decode(&demo)
 if len(demo.Stats) != 4 { t.Fatal("demo") }
 resp, _ = http.Post(srv.URL+"/api/notebook", "application/json", strings.NewReader(`{"query": "", "sessions": 3, "minutes": 60, "weeks": 4}`))
 if resp.StatusCode != 200 { t.Fatalf("post %d", resp.StatusCode) }
 resp, _ = http.Post(srv.URL+"/api/notebook", "application/json", strings.NewReader(`{"sessions": 0, "minutes": 60, "weeks": 4}`))
 if resp.StatusCode != 400 { t.Fatalf("bad post %d", resp.StatusCode) }
 resp, _ = http.Get(srv.URL + "/")
 buf := make([]byte, 4096); n, _ := resp.Body.Read(buf)
 if !strings.Contains(string(buf[:n]), "ARA 1784") { t.Fatal("home") }
}
