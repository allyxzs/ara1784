package main

import ("encoding/json"; "fmt"; "os")

func formatResult(r Result, lang string) string {
 slogan, ok := Slogans[lang]; if !ok { slogan = Slogans["en"] }
 out := fmt.Sprintf("ARA 1784 %s\n", slogan)
 for _, m := range r.Stats { out += fmt.Sprintf("%s: %s\n", Labels[m.K], m.V) }
 for _, i := range r.Items { out += fmt.Sprintf("- %s (%s) — %s\n", i.Title, i.Tag, i.Sub) }
 for _, x := range r.Notes { out += fmt.Sprintf("* %s\n", Labels[x]) }
 return out
}
func main() {
 args := os.Args[1:]; lang := "en"
 for i, a := range args { if a == "--lang" && i+1 < len(args) { lang = args[i+1]; args = append(args[:i], args[i+2:]...); break } }
 cmd := "demo"; if len(args) > 0 { cmd = args[0] }
 fail := func(e error) { fmt.Fprintln(os.Stderr, "error:", e); os.Exit(2) }
 switch cmd {
 case "--version", "version": fmt.Println("ara1784 1.0.0")
 case "demo":
  r, err := Compute(DemoInput); if err != nil { fail(err) }; fmt.Print(formatResult(r, lang))
 case "notebook":
  if len(args) < 2 { fmt.Fprintln(os.Stderr, "usage: ara1784 notebook <file.json>"); os.Exit(2) }
  data, err := os.ReadFile(args[1]); if err != nil { fail(err) }
  var in Input; if err := json.Unmarshal(data, &in); err != nil { fail(err) }
  r, err := Compute(in); if err != nil { fail(err) }; fmt.Print(formatResult(r, lang))
 case "grafico":
  if len(args) > 1 { if err := os.WriteFile(args[1], []byte(GraficoSVG()), 0644); err != nil { fail(err) } } else { fmt.Print(GraficoSVG()) }
 case "serve":
  if err := serve(); err != nil { fail(err) }
 default:
  fmt.Fprintf(os.Stderr, "unknown command: %s (demo|notebook|grafico|serve|--version)\n", cmd); os.Exit(2)
 }
}
