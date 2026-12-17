# ARA 1148 · Apoio de Saúde Bucal

[English](README.md) · **Português** · [Español](README.es.md)

![ARA 1148 demo](assets/demo.gif)

<img src="assets/logo.svg" alt="ARA 1148 logo" width="96" align="left">

**Um kit prático e um checklist calmo — apoio que cabe nos minutos que você realmente tem.**

O ARA 1148 oferece suporte prático em saúde bucal: conte seu objetivo, o que já tem, quantos minutos por dia e flags como sensibilidade, aparelho ou boca seca, e ele devolve o que falta no kit, uma rotina cronometrada que cabe nos seus minutos, um ritmo semanal e recomendações gentis. Go, só biblioteca padrão, tudo local.

<br clear="left">

![Print da interface](assets/print.png)

## O que faz

- **Conferência do kit** — seis essenciais (escova macia, pasta com flúor, fio dental, escova interdental, limpador de língua, timer); o que tem vs o que falta num olhar.
- **Rotina cronometrada** — passos ajustados aos seus minutos por dia, nunca uma agenda de fantasia.
- **Ciente da situação** — sensibilidade, aparelho e boca seca ajustam plano e recomendações.
- **Honestidade com sinais de alerta** — dor ou inchaço muda a resposta para 'procure um dentista prontamente', plano depois.
- **Página checklist coral** — marque o kit de hoje e veja o progresso encher; EN padrão, seletor PT/ES, preferência salva.
- **Ritmo semanal** — o que é diário, o que é semanal, quando trocar a escova.

![Gráfico gerado pelo agente](assets/grafico.svg)

## Exemplo real (demo determinística)

```console
$ ./bin/ara1148 demo
ARA 1148 Oral Health Support — demo (2026-12-17)
Kit: 4/6 ready · Missing: interdental_brush, tongue_cleaner
Plan: 8 min/day · Steps today: 5
Recommendations: complete_kit, gentle_pressure, sensitivity_paste
```

Analise seus próprios dados de um arquivo JSON (veja `exemplo/apoio.json`):

```console
./bin/ara1148 plan exemplo/apoio.json
```

## Como rodar

```console
./bin/ara1148 serve     # http://127.0.0.1:11480
./bin/ara1148 demo
./bin/ara1148 plan exemplo/apoio.json
./bin/ara1148 grafico assets/grafico.svg
make check
```

O inglês é o idioma padrão da interface; português e espanhol estão a um clique (seletor EN/PT/ES, preferência salva no navegador). A CLI aceita `--lang en|pt|es` onde imprime orientações.

## API

- `GET /` — interface web trilíngue (EN padrão, PT, ES)
- `GET /api/health` → `{"ok":true,"agente":"ara1148","porta":11480}`
- `GET /api/demo` — demo fictícia determinística em JSON
- `POST /api/plan` — {goal, owned, minutesPerDay, sensitive, braces, dryMouth, pain, swelling} → faltas do kit, plano cronometrado, recomendações

## Testes

Rode `make check`: executa toda a suíte (núcleo, health/demo HTTP, paridade do dicionário trilíngue — mesmas chaves em EN/PT/ES — e os três READMEs linkados), regenera o gráfico e compara byte a byte, e roda a demo e o arquivo de exemplo. Sem rede.

## Privacidade

Local e privado por desenho: o servidor escuta só em `127.0.0.1`, sem conta, sem telemetria, sem CDN e sem chamada externa. Seus registros nunca saem desta máquina; nada é guardado a menos que você salve o JSON.

## Limites honestos

Isto é um companheiro de organização/educação, **não é aconselhamento médico nem diagnóstico**. Não examina você, não lê radiografias e não substitui um dentista. **Dor, inchaço, febre, trauma, dente quebrado ou sangramento que não para: procure um dentista prontamente** (urgência se o inchaço se espalhar ou houver dificuldade para respirar/engolir). Os limiares aqui são heurísticas simples de reflexão, não regras clínicas.

## Licença

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
