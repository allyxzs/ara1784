# ARA 1784 — Cuaderno del Deporte Brasileño

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="ARA 1784 logo">

> Del fútbol de várzea a la roda de capoeira: un cuaderno de las tradiciones deportivas brasileñas.

## Qué hace

Un cuaderno de deportes y tradiciones brasileñas —futsal, futevôlei, capoeira, jiu-jitsu brasileño, frescobol, peteca, biribol, taco y más— con búsqueda por nombre, lugar o nota. Indica sesiones semanales, minutos y semanas para estimar el volumen de práctica y la intensidad media de las tradiciones elegidas.

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Demo (sin conexión, determinista)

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

## Cómo ejecutarlo

```console
./bin/ara1784 serve        # http://127.0.0.1:17840
./bin/ara1784 notebook exemplo/caderno.json
./bin/ara1784 grafico assets/grafico.svg
make check
```

Solo local: el servidor escucha en `127.0.0.1:17840`. Sin red, sin telemetría, sin dependencias: solo biblioteca estándar de Go. La interfaz web es trilingüe completa (selector EN/PT/ES, preferencia guardada en el navegador, inglés por defecto).

## API

`GET /api/health` → `{"ok":true,"agente":"ara1784","porta":17840}` · `GET /api/demo` · `POST /api/notebook` with the example JSON.

## Pruebas

`make check` ejecuta las pruebas (incluida la cobertura trilingüe de UI/READMEs), regenera el gráfico y lo compara byte a byte, y ejecuta la demo más el comando principal con el ejemplo incluido.

## Privacidad

Todo corre en tu máquina. Tus datos nunca salen de `127.0.0.1`; la única preferencia guardada es el idioma de la interfaz en localStorage.

## Límites honestos

Cuaderno cultural con orígenes simplificados en una línea e intensidades subjetivas; las tradiciones varían por región y comunidad: aprende de practicantes locales. El volumen de práctica es una estimación, no consejo de salud.

## Licencia

MIT © 2026 allyxzs
