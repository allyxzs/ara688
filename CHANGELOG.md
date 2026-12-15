# Changelog

## 1.0.0 — 2026-12-15

- Lançamento do ARA 688 — Gatilhos Contextuais (Go, só biblioteca
  padrão), da família 6xx de Automação & Integrações.
- Regras locais por hora (janela que atravessa a meia-noite), dia da
  semana, clima informado (condição, temperatura, chuva), presença,
  agenda (contém texto, livre nas próximas horas) e prioridade.
- Avaliação determinística com explicação condição a condição:
  disparou ou não, e exatamente por quê.
- Simulação do dia: as mesmas regras em vários momentos declarados,
  com contagem de disparos e primeira hora de cada regra.
- Estação meteorológica caseira em `127.0.0.1:6880`: relógio,
  barômetro e termômetro reagem aos controles; JSON editável chama
  `/api/avaliar` e `/api/simular`; API com `/api/health` e `/api/demo`.
- CLI `demo`, `avaliar`, `simular`, `serve`, `grafico`, `--version` e
  `help`; gráfico SVG (quadro de pinos do dia) gerado pelo próprio
  código, determinístico byte a byte.
- Nenhum clima, agenda ou presença é buscado fora da máquina e
  nenhuma ação real é executada: o agente diz o que dispararia.
