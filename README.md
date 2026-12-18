# ARA 1784 — Brazilian Sport Notebook

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="ARA 1784 logo">

> From várzea football to capoeira roda: a notebook of Brazilian sporting traditions.

## What it does

A notebook of Brazilian sports and traditions — futsal, futevôlei, capoeira, Brazilian jiu-jitsu, frescobol, peteca, biribol, taco and more — searchable by name, place or note. Add your weekly sessions, minutes and weeks to estimate practice volume and average intensity of the traditions you picked.

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Demo (offline, deterministic)

```console
$ ./bin/ara1784 demo
ARA 1784 From várzea football to capoeira roda: a notebook of Brazilian sporting traditions.
Traditions found: 10
Weekly minutes: 180
Total hours: 12.0
Avg intensity /10: 6.7
- Futsal (8/10) — indoor courts · fast five-a-side, born in South America, huge in Brazil
- Futevôlei (8/10) — Rio beaches · football-volleyball over a net, feet and chest only
- Jiu-jitsu brasileiro (8/10) — dojos · grappling art developed by the Gracie family
- Futebol de várzea (7/10) — neighbourhood fields · amateur football on local pitches, Sunday leagues
- Vôlei de praia (7/10) — beach courts · beach volleyball pairs under the sun
- Capoeira (7/10) — roda circle · Afro-Brazilian martial art with music and ginga
- Peteca (6/10) — courts and backyards · shuttlecock struck by hand over a net, Indigenous roots
- Biribol (6/10) — swimming pools · volleyball played inside a pool
- Frescobol (5/10) — beach shoreline · cooperative paddle ball, keep the rally alive
- Taco (bete-ombro) (5/10) — streets · street bat-and-wicket game with two pairs
* Traditions live locally — learn names, rules and respect from practitioners.
```

## Run it

```console
./bin/ara1784 serve        # http://127.0.0.1:17840
./bin/ara1784 notebook exemplo/caderno.json
./bin/ara1784 grafico assets/grafico.svg
make check
```

Local only: the server binds to `127.0.0.1:17840`. No network calls, no telemetry, no dependencies — Go standard library only. The web UI is fully trilingual (EN/PT/ES selector, preference saved in your browser, English by default).

## API

`GET /api/health` → `{"ok":true,"agente":"ara1784","porta":17840}` · `GET /api/demo` · `POST /api/notebook` with the example JSON.

## Tests

`make check` runs the test suite (including trilingual UI/README coverage), regenerates the chart and diffs it byte-for-byte, and runs the demo plus the main command on the bundled example.

## Privacy

Everything runs on your machine. Your data never leaves `127.0.0.1`; the only stored preference is the UI language in localStorage.

## Honest limits

Cultural notebook with simplified one-line origins and subjective intensity scores; traditions vary by region and community — learn from local practitioners. Practice volume is an estimate, not health advice.

## License

MIT © 2026 allyxzs
