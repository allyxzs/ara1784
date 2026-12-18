package main

import ("fmt"; "strings")

func GraficoSVG() string {
 r, _ := Compute(DemoInput)
 const W = 880; rowH := 44; H := 96 + len(r.Bars)*rowH
 esc := strings.NewReplacer("&", "&amp;", "<", "&lt;").Replace
 var b strings.Builder
 fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" font-family="sans-serif">`, W, H)
 fmt.Fprintf(&b, `<rect width="%d" height="%d" fill="#120d24"/>`, W, H)
 fmt.Fprintf(&b, `<text x="36" y="46" font-size="26" font-weight="800" fill="#f5f3ff">ARA 1784 — Brazilian Sport Notebook</text>`)
 for i, bar := range r.Bars {
  y := 76 + i*rowH; pct := bar.Pct; if pct > 100 { pct = 100 }; if pct < 0 { pct = 0 }
  w := float64(pct) / 100 * 480; if w < 4 { w = 4 }
  lab := bar.V
  if !strings.Contains(lab, "·") { lab = Labels[bar.K] + " · " + bar.V }
  fmt.Fprintf(&b, `<text x="36" y="%d" font-size="16" fill="#bdb2dd">%s</text>`, y+20, esc(lab))
  fmt.Fprintf(&b, `<rect x="36" y="%d" width="480" height="12" rx="6" fill="#ffffff22"/>`, y+26)
  fmt.Fprintf(&b, `<rect x="36" y="%d" width="%.1f" height="12" rx="6" fill="#a78bfa"/>`, y+26, w)
  fmt.Fprintf(&b, `<text x="532" y="%d" font-size="16" font-weight="700" fill="#a78bfa">%d%%</text>`, y+38, bar.Pct)
 }
 b.WriteString("</svg>\n")
 return b.String()
}
