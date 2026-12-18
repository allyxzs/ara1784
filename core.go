package main

// ARA 1784 Brazilian Sport Notebook — core logic (pure, testable).

import ("fmt"; "sort"; "strings")
type Tradition struct{ Name, Place, Note string; Intensity int }
var Catalog = []Tradition{
 {"Futebol de várzea","neighbourhood fields","amateur football on local pitches, Sunday leagues",7},
 {"Futsal","indoor courts","fast five-a-side, born in South America, huge in Brazil",8},
 {"Vôlei de praia","beach courts","beach volleyball pairs under the sun",7},
 {"Futevôlei","Rio beaches","football-volleyball over a net, feet and chest only",8},
 {"Capoeira","roda circle","Afro-Brazilian martial art with music and ginga",7},
 {"Jiu-jitsu brasileiro","dojos","grappling art developed by the Gracie family",8},
 {"Frescobol","beach shoreline","cooperative paddle ball, keep the rally alive",5},
 {"Peteca","courts and backyards","shuttlecock struck by hand over a net, Indigenous roots",6},
 {"Biribol","swimming pools","volleyball played inside a pool",6},
 {"Taco (bete-ombro)","streets","street bat-and-wicket game with two pairs",5},
}
type Input struct{ Query string `json:"query"`; Sessions float64 `json:"sessions"`; Minutes float64 `json:"minutes"`; Weeks float64 `json:"weeks"` }
var DemoInput = Input{Query:"",Sessions:3,Minutes:60,Weeks:4}
func Compute(in Input) (Result,error){
 if in.Sessions<1||in.Sessions>14 { return Result{},fmt.Errorf("sessions must be 1-14") }
 if in.Minutes<10||in.Minutes>300 { return Result{},fmt.Errorf("minutes must be 10-300") }
 if in.Weeks<1||in.Weeks>52 { return Result{},fmt.Errorf("weeks must be 1-52") }
 q:=strings.ToLower(strings.TrimSpace(in.Query)); var rows []Tradition
 for _,t:=range Catalog{ if q==""||strings.Contains(strings.ToLower(t.Name+" "+t.Place+" "+t.Note),q){ rows=append(rows,t) } }
 sort.Slice(rows,func(i,j int)bool{return rows[i].Intensity>rows[j].Intensity})
 weekly:=in.Sessions*in.Minutes; totalH:=weekly*in.Weeks/60; avg:=0.0
 res:=Result{}
 for _,t:=range rows{ avg+=float64(t.Intensity)
   res.Items=append(res.Items,Item{Title:t.Name,Sub:t.Place+" · "+t.Note,Tag:fmt.Sprintf("%d/10",t.Intensity)})
   res.Bars=append(res.Bars,Bar{K:"intensity",Pct:t.Intensity*10,V:fmt.Sprintf("%s · %d",t.Name,t.Intensity)}) }
 if len(rows)>0{ avg/=float64(len(rows)) }
 res.Stats=[]Stat{{K:"matches",V:fmt.Sprintf("%d",len(rows))},{K:"weekly",V:fmt.Sprintf("%.0f",weekly)},
   {K:"total",V:fmt.Sprintf("%.1f",totalH)},{K:"intensity",V:fmt.Sprintf("%.1f",avg)}}
 if len(rows)==0{ res.Notes=[]string{"empty"} } else { res.Notes=[]string{"local"}; if weekly>600{ res.Notes=append(res.Notes,"load") } }
 if res.Items==nil{res.Items=[]Item{}}; if res.Bars==nil{res.Bars=[]Bar{}}
 return res,nil
}

type Stat struct{ K string `json:"k"`; V string `json:"v"` }
type Bar struct{ K string `json:"k"`; Pct int `json:"pct"`; V string `json:"v"` }
type Item struct{ Title string `json:"title"`; Sub string `json:"sub"`; Tag string `json:"tag"` }
type Result struct{
 Stats []Stat `json:"stats"`; Bars []Bar `json:"bars"`; Items []Item `json:"items"`; Notes []string `json:"notes"`
}
var Labels = map[string]string{"matches": "Traditions found", "weekly": "Weekly minutes", "total": "Total hours", "intensity": "Avg intensity /10", "local": "Traditions live locally — learn names, rules and respect from practitioners.", "load": "High weekly volume: build up gradually and rest between hard days.", "empty": "No tradition matches — clear the search to see the whole notebook."}
var Slogans = map[string]string{"en": "From várzea football to capoeira roda: a notebook of Brazilian sporting traditions.", "pt": "Do futebol de várzea à roda de capoeira: um caderno das tradições esportivas brasileiras.", "es": "Del fútbol de várzea a la roda de capoeira: un cuaderno de las tradiciones deportivas brasileñas."}
