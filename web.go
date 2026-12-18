package main

import ("encoding/json"; "fmt"; "net/http")

const Porta = 17840

func handler() http.Handler {
 mux := http.NewServeMux()
 mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
  if r.URL.Path != "/" { http.NotFound(w, r); return }
  w.Header().Set("Content-Type", "text/html; charset=utf-8")
  fmt.Fprint(w, paginaHTML)
 })
 mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
  w.Header().Set("Content-Type", "application/json")
  fmt.Fprintf(w, `{"ok":true,"agente":"ara1784","porta":%d}`, Porta)
 })
 mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
  res, _ := Compute(DemoInput)
  w.Header().Set("Content-Type", "application/json")
  json.NewEncoder(w).Encode(res)
 })
 mux.HandleFunc("/api/notebook", func(w http.ResponseWriter, r *http.Request) {
  if r.Method != http.MethodPost { http.Error(w, "method", 405); return }
  var in Input
  if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
   w.WriteHeader(400); fmt.Fprintf(w, `{"error":%q}`, err.Error()); return }
  res, err := Compute(in)
  w.Header().Set("Content-Type", "application/json")
  if err != nil { w.WriteHeader(400); fmt.Fprintf(w, `{"error":%q}`, err.Error()); return }
  json.NewEncoder(w).Encode(res)
 })
 return mux
}
func serve() error {
 fmt.Printf("ARA 1784 on http://127.0.0.1:%d\n", Porta)
 return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", Porta), handler())
}
