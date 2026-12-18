package main

import ("encoding/json"; "os"; "regexp"; "strings"; "testing")

func TestDemo(t *testing.T) {
 r, err := Compute(DemoInput); if err != nil { t.Fatal(err) }
 if len(r.Stats) != 4 || len(r.Bars) == 0 || len(r.Items) == 0 { t.Fatalf("bad demo: %+v", r) }
 for _, b := range r.Bars { if b.Pct < 0 || b.Pct > 100 { t.Fatalf("pct %d", b.Pct) } }
}
func TestInvalid(t *testing.T) {
 var in Input
 json.Unmarshal([]byte(`{"sessions": 0, "minutes": 60, "weeks": 4}`), &in)
 if _, err := Compute(in); err == nil { t.Fatal("expected error") }
}
func TestGraficoDeterministic(t *testing.T) {
 if GraficoSVG() != GraficoSVG() || !strings.HasPrefix(GraficoSVG(), "<svg") { t.Fatal("grafico") }
}
func TestTrilingual(t *testing.T) {
 for _, x := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "localStorage"} {
  if !strings.Contains(paginaHTML, x) { t.Fatalf("missing %s", x) } }
 m := regexp.MustCompile(`(?s)const I18N = (\{.*\});\nconst FIELDS`).FindStringSubmatch(paginaHTML)
 if m == nil { t.Fatal("no I18N") }
 var dict map[string]map[string]string
 if err := json.Unmarshal([]byte(m[1]), &dict); err != nil { t.Fatal(err) }
 if len(dict["en"]) != len(dict["pt"]) || len(dict["en"]) != len(dict["es"]) { t.Fatal("dict sizes") }
 for k := range dict["en"] { if _, ok := dict["pt"][k]; !ok { t.Fatalf("pt missing %s", k) }
  if _, ok := dict["es"][k]; !ok { t.Fatalf("es missing %s", k) } }
 for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
  txt, err := os.ReadFile(f); if err != nil { t.Fatal(err) }
  if !strings.Contains(string(txt), "README.pt-BR.md") || !strings.Contains(string(txt), "README.es.md") {
   t.Fatalf("%s links", f) } }
}
