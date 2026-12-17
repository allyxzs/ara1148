# ARA 1148 · Apoyo de Salud Bucal

[English](README.md) · [Português](README.pt-BR.md) · **Español**

![ARA 1148 demo](assets/demo.gif)

<img src="assets/logo.svg" alt="ARA 1148 logo" width="96" align="left">

**Un kit práctico y una lista tranquila — apoyo que encaja en los minutos que realmente tienes.**

ARA 1148 ofrece apoyo práctico en salud bucal: cuéntale tu objetivo, qué ya tienes, cuántos minutos al día y banderas como sensibilidad, brackets o boca seca, y devuelve qué falta en el kit, una rutina cronometrada que encaja en tus minutos, un ritmo semanal y recomendaciones amables. Go, solo biblioteca estándar, todo local.

<br clear="left">

![Captura de la interfaz](assets/print.png)

## Qué hace

- **Revisión del kit** — seis esenciales (cepillo suave, pasta con flúor, hilo, cepillo interdental, limpiador de lengua, temporizador); qué tienes vs qué falta de un vistazo.
- **Rutina cronometrada** — pasos ajustados a tus minutos por día, nunca una agenda de fantasía.
- **Consciente de la situación** — sensibilidad, brackets y boca seca ajustan plan y recomendaciones.
- **Honestidad ante señales de alerta** — dolor o hinchazón cambia la respuesta a 'acude pronto a un dentista', el plan después.
- **Página lista coral** — marca el kit de hoy y mira llenarse el progreso; EN predeterminado, selector PT/ES, preferencia guardada.
- **Ritmo semanal** — qué es diario, qué es semanal, cuándo cambiar el cepillo.

![Gráfico generado por el agente](assets/grafico.svg)

## Ejemplo real (demo determinista)

```console
$ ./bin/ara1148 demo
ARA 1148 Oral Health Support — demo (2026-12-17)
Kit: 4/6 ready · Missing: interdental_brush, tongue_cleaner
Plan: 8 min/day · Steps today: 5
Recommendations: complete_kit, gentle_pressure, sensitivity_paste
```

Analiza tus propios datos desde un archivo JSON (ver `exemplo/apoio.json`):

```console
./bin/ara1148 plan exemplo/apoio.json
```

## Cómo ejecutarlo

```console
./bin/ara1148 serve     # http://127.0.0.1:11480
./bin/ara1148 demo
./bin/ara1148 plan exemplo/apoio.json
./bin/ara1148 grafico assets/grafico.svg
make check
```

El inglés es el idioma predeterminado de la interfaz; portugués y español están a un clic (selector EN/PT/ES, preferencia guardada en el navegador). La CLI acepta `--lang en|pt|es` donde imprime orientaciones.

## API

- `GET /` — interfaz web trilingüe (EN predeterminado, PT, ES)
- `GET /api/health` → `{"ok":true,"agente":"ara1148","porta":11480}`
- `GET /api/demo` — demo ficticia determinista en JSON
- `POST /api/plan` — {goal, owned, minutesPerDay, sensitive, braces, dryMouth, pain, swelling} → faltantes del kit, plan cronometrado, recomendaciones

## Pruebas

Ejecuta `make check`: corre toda la suite (núcleo, health/demo HTTP, paridad del diccionario trilingüe — mismas claves en EN/PT/ES — y los tres README enlazados), regenera el gráfico y lo compara byte a byte, y ejecuta la demo y el archivo de ejemplo. Sin red.

## Privacidad

Local y privado por diseño: el servidor escucha solo en `127.0.0.1`, sin cuenta, sin telemetría, sin CDN y sin llamadas externas. Tus registros nunca salen de esta máquina; nada se guarda salvo que guardes el JSON tú mismo.

## Límites honestos

Esto es un compañero de organización/educación, **no es consejo médico ni un diagnóstico**. No puede examinarte, leer radiografías ni reemplazar a un dentista. **Dolor, hinchazón, fiebre, trauma, un diente roto o sangrado que no se detiene: acude pronto a un dentista** (urgencias si la hinchazón se extiende o cuesta respirar/tragar). Los umbrales aquí son heurísticas simples de reflexión, no reglas clínicas.

## Licencia

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
