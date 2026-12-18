<p align="center"><img src="assets/demo.gif" alt="Demo de ARA 1548" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="Logo de ARA 1548" width="120"></p>

# ARA 1548 — Explicador del Derecho de Huelga

**Un tablero de carteles de piquete que explica los requisitos de la huelga y los servicios esenciales — solo en su máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1548/actions/workflows/ci.yml/badge.svg)

> ⚖️ **Explicador educativo solamente — esto no es asesoramiento jurídico.** No sustituye a un abogado, un sindicato ni un organismo oficial. Las reglas de huelga varían por categoría, convenio colectivo y jurisdicción; consulte siempre fuentes oficiales (legislación, tribunales laborales, su sindicato) para su caso concreto antes de actuar.

## Qué hace

ARA 1548 explica, en términos educativos genéricos, cómo suelen estructurarse los requisitos de una huelga. Déle un escenario — actividad, día en que se dio el aviso, inicio planificado y lo que ya se hizo — y responde con un cartel de piquete:

- **Clasificación de la actividad**: esencial (salud, agua/alcantarillado, energía/gas/combustibles, telecomunicaciones, transporte público, distribución de alimentos y medicamentos, servicios funerarios, compensación bancaria), sensible (educación, administración pública) o común.
- **Plazo de aviso previo**: 72h para servicios esenciales, 48h para los demás en este modelo educativo — con la fecha de inicio regular más temprano calculada desde el aviso.
- **Lista de siete requisitos**: aprobación en asamblea, intento previo de negociación, empleador notificado formalmente, plazo de aviso respetado, público/usuarios avisados, plan de personal mínimo, piquete pacífico.
- **Puntuación de preparación y veredicto** (`ready` / `almost_ready` / `not_ready`), los deberes durante la huelga y la línea de tiempo de plazos (aviso → inicio más temprano → inicio planificado).
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada, CLI + API JSON local, demo determinista sin conexión y gráfico SVG generado por el propio código.

## Interfaz

![ARA 1548](assets/print.png)

## Gráfico generado por el propio código

![gráfico](assets/grafico.svg)

## Cómo ejecutar

Sin dependencias externas. Go, solo biblioteca estándar.

```bash
./bin/ara1548 demo
./bin/ara1548 demo --lang es
./bin/ara1548 explain exemplo/cenario.json
./bin/ara1548 grafico assets/grafico.svg
./bin/ara1548 serve   # http://127.0.0.1:15480
make check
```

## Demo determinista

```text
ARA 1548 — Strike Rights Explainer (demo, 2026-12-18)
- hospital_health        essential notice  96h/72h earliest 2026-12-18 planned 2026-12-19 score  86% not_ready
  assembly=OK negotiation=OK employer_notice=OK notice_period=OK public_notice=X minimum_staffing=OK peaceful_picket=OK
- public_transport       essential notice  96h/72h earliest 2026-12-17 planned 2026-12-18 score 100% ready
  assembly=OK negotiation=OK employer_notice=OK notice_period=OK public_notice=OK minimum_staffing=OK peaceful_picket=OK
- retail                 standard  notice  72h/48h earliest 2026-12-18 planned 2026-12-19 score  86% almost_ready
  assembly=OK negotiation=OK employer_notice=OK notice_period=OK public_notice=! minimum_staffing=! peaceful_picket=OK
Educational explainer only — not legal advice. It does not replace a lawyer, a union or an official body; rules vary by category and jurisdiction, so check official sources.
```

El cartel del hospital muestra la trampa clásica: el plazo de aviso está bien, pero un servicio esencial que no avisó al público **aún no está listo**. El cartel del comercio está solo *casi* listo — el aviso al público y el plan de personal allí son alertas, no bloqueos.

## API

Solo local, en `127.0.0.1:15480`:

- `GET /api/health` → `{"ok":true,"agente":"ara1548","porta":15480}`
- `GET /api/demo` → informes de los tres escenarios de la demo, más la advertencia
- `POST /api/explain` con `{"scenarios":[{...}]}` (ver `exemplo/cenario.json`) → informes más la advertencia

Campos del escenario: `activity`, `notice_date`, `planned_start` (ambos `YYYY-MM-DD`), `assembly_approved`, `negotiation_attempted`, `employer_notified`, `public_notified`, `minimum_staffing`, `peaceful_picket`.

## Pruebas

```bash
make check   # go vet + go test + diff del gráfico + demo + ejemplo
```

Las pruebas cubren la clasificación esencial/sensible/común, las reglas de aviso de 72h/48h, los veredictos de la lista, la línea de tiempo de plazos, errores de validación, el determinismo del gráfico, la API, la página trilingüe (mismo conjunto de claves i18n en EN/PT/ES, selector, preferencia guardada) y los tres README.

## Privacidad

Local y privado: el servidor escucha solo en `127.0.0.1:15480`, sin peticiones externas, sin CDN y sin telemetría. Su escenario nunca sale de su máquina.

## Límites honestos

- Esto es un **modelo educativo**, no la ley de ningún lugar específico: la lista de actividades esenciales, los plazos de 72h/48h y la lista de requisitos son la estructura comúnmente enseñada, simplificada. Las reglas reales varían por categoría, convenio colectivo y jurisdicción — **consulte fuentes oficiales** y hable con su sindicato o un abogado.
- Las fechas tienen granularidad de día (horas de aviso = días enteros × 24); los plazos reales pueden contar días hábiles u horas exactas.
- Explica requisitos; no juzga si una huelga es justa, abusiva o legal en un caso concreto — eso corresponde a sindicatos, abogados y tribunales.

## Licencia

MIT © 2026 allyxzs — ver [LICENSE](LICENSE).
