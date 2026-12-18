<p align="center"><img src="assets/demo.gif" alt="Demo do ARA 1548" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="Logo do ARA 1548" width="120"></p>

# ARA 1548 — Explicador do Direito de Greve

**Um quadro de cartazes de piquete que explica os requisitos da greve e os serviços essenciais — só na sua máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1548/actions/workflows/ci.yml/badge.svg)

> ⚖️ **Explicador educacional apenas — isto não é orientação jurídica.** Não substitui advogado, sindicato ou órgão oficial. As regras de greve variam por categoria, convenção coletiva e jurisdição; confira sempre fontes oficiais (legislação, Justiça do Trabalho, seu sindicato) para o seu caso concreto antes de agir.

## O que faz

O ARA 1548 explica, em termos educacionais genéricos, como os requisitos de uma greve costumam ser estruturados. Informe um cenário — atividade, dia em que o aviso foi dado, início planejado e o que já foi feito — e ele responde com um cartaz de piquete:

- **Classificação da atividade**: essencial (saúde, água/esgoto, energia/gás/combustíveis, telecomunicações, transporte público, distribuição de alimentos e medicamentos, serviços funerários, compensação bancária), sensível (educação, administração pública) ou comum.
- **Prazo de aviso prévio**: 72h para serviços essenciais, 48h para os demais neste modelo educacional — com a data de início regular mais cedo calculada a partir do aviso.
- **Checklist de sete requisitos**: aprovação em assembleia, tentativa prévia de negociação, empregador notificado formalmente, prazo de aviso respeitado, público/usuários avisados, plano de equipe mínima, piquete pacífico.
- **Pontuação de preparo e veredito** (`ready` / `almost_ready` / `not_ready`), os deveres durante a greve e a linha do tempo de prazos (aviso → início mais cedo → início planejado).
- Interface trilíngue EN (padrão) / PT / ES com preferência salva, CLI + API JSON local, demo determinística offline e gráfico SVG gerado pelo próprio código.

## Interface

![ARA 1548](assets/print.png)

## Gráfico gerado pelo próprio código

![gráfico](assets/grafico.svg)

## Como rodar

Sem dependências externas. Go, só biblioteca padrão.

```bash
./bin/ara1548 demo
./bin/ara1548 demo --lang pt
./bin/ara1548 explain exemplo/cenario.json
./bin/ara1548 grafico assets/grafico.svg
./bin/ara1548 serve   # http://127.0.0.1:15480
make check
```

## Demo determinística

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

O cartaz do hospital mostra a armadilha clássica: o prazo de aviso está certo, mas um serviço essencial que não avisou o público **ainda não está pronto**. O cartaz do comércio está só *quase* pronto — aviso ao público e plano de equipe ali são alertas, não bloqueios.

## API

Só local, em `127.0.0.1:15480`:

- `GET /api/health` → `{"ok":true,"agente":"ara1548","porta":15480}`
- `GET /api/demo` → relatórios dos três cenários da demo, mais a ressalva
- `POST /api/explain` com `{"scenarios":[{...}]}` (ver `exemplo/cenario.json`) → relatórios mais a ressalva

Campos do cenário: `activity`, `notice_date`, `planned_start` (ambos `YYYY-MM-DD`), `assembly_approved`, `negotiation_attempted`, `employer_notified`, `public_notified`, `minimum_staffing`, `peaceful_picket`.

## Testes

```bash
make check   # go vet + go test + diff do gráfico + demo + exemplo
```

Os testes cobrem a classificação essencial/sensível/comum, as regras de aviso de 72h/48h, os vereditos do checklist, a linha do tempo de prazos, erros de validação, o determinismo do gráfico, a API, a página trilíngue (mesmo conjunto de chaves i18n em EN/PT/ES, seletor, preferência salva) e os três READMEs.

## Privacidade

Local e privado: o servidor escuta só em `127.0.0.1:15480`, sem requisições externas, sem CDN e sem telemetria. Seu cenário nunca sai da sua máquina.

## Limites honestos

- Isto é um **modelo educacional**, não a lei de nenhum lugar específico: a lista de atividades essenciais, os prazos de 72h/48h e o checklist são a estrutura comumente ensinada, simplificada. As regras reais variam por categoria, convenção coletiva e jurisdição — **confira fontes oficiais** e fale com seu sindicato ou um advogado.
- As datas têm granularidade de dia (horas de aviso = dias inteiros × 24); prazos reais podem contar dias úteis ou horas exatas.
- Ele explica requisitos; não julga se uma greve é justa, abusiva ou legal num caso concreto — isso é papel de sindicatos, advogados e tribunais.

## Licença

MIT © 2026 allyxzs — ver [LICENSE](LICENSE).
