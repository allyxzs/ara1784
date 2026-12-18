# ARA 1784 — Caderno do Esporte Brasileiro

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="ARA 1784 logo">

> Do futebol de várzea à roda de capoeira: um caderno das tradições esportivas brasileiras.

## O que faz

Um caderno de esportes e tradições brasileiras — futsal, futevôlei, capoeira, jiu-jitsu brasileiro, frescobol, peteca, biribol, taco e mais — com busca por nome, lugar ou nota. Informe sessões semanais, minutos e semanas para estimar o volume de prática e a intensidade média das tradições escolhidas.

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Demo (offline, determinística)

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

## Como rodar

```console
./bin/ara1784 serve        # http://127.0.0.1:17840
./bin/ara1784 notebook exemplo/caderno.json
./bin/ara1784 grafico assets/grafico.svg
make check
```

Só local: o servidor escuta em `127.0.0.1:17840`. Sem rede, sem telemetria, sem dependências — só biblioteca padrão de Go. A interface web é trilíngue completa (seletor EN/PT/ES, preferência salva no navegador, inglês padrão).

## API

`GET /api/health` → `{"ok":true,"agente":"ara1784","porta":17840}` · `GET /api/demo` · `POST /api/notebook` with the example JSON.

## Testes

`make check` roda os testes (incluindo cobertura trilíngue de UI/READMEs), regenera o gráfico e compara byte a byte, e roda a demo mais o comando principal no exemplo incluído.

## Privacidade

Tudo roda na sua máquina. Seus dados nunca saem de `127.0.0.1`; a única preferência guardada é o idioma da interface no localStorage.

## Limites honestos

Caderno cultural com origens simplificadas em uma linha e intensidades subjetivas; tradições variam por região e comunidade — aprenda com praticantes locais. Volume de prática é estimativa, não orientação de saúde.

## Licença

MIT © 2026 allyxzs
