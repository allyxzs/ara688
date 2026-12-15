# ARA 688 · Gatilhos Contextuais

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="120" alt="Logo do ARA 688 — barômetro de latão">

> **Fluxos disparados por hora, clima, agenda e presença** — na estação
> meteorológica caseira, sem buscar nada fora da sua máquina.

Família **ARA 6xx · Automação & Integrações**. O 688 é a tábua de
madeira na parede: relógio, barômetro e termômetro. Você informa o
contexto (que horas são, como está o céu, o que tem na agenda, quem
está em casa) e as suas regras; ele diz **o que dispararia, em que
ordem de prioridade, e exatamente por quê** — condição a condição,
com ✓ e ✗. Nenhum serviço de clima é consultado, nenhuma presença é
detectada, nenhuma ação real é executada: é o ensaio antes de ligar
a automação de verdade.

![A estação meteorológica caseira](assets/print.png)

## O que ele faz

- **Regras contextuais locais** combinando:
  - `hora_entre` — janela de horário, inclusive atravessando a
    meia-noite (`22:00`–`06:00`);
  - `dias` — dias da semana (`seg`…`dom`);
  - clima **informado por você**: `clima_condicoes` (`ensolarado`,
    `nublado`, `chuva`, `tempestade`, `nevoa`, `neve`), `temp_min_c`,
    `temp_max_c`, `chuva_min_mm`, `chuva_max_mm`;
  - `presenca` — `"casa"` ou `"ausente"`;
  - agenda: `agenda_contem` (texto em algum evento de hoje) e
    `sem_evento_nas_proximas_horas` (janela livre à frente).
- **Explicação do disparo**: cada regra devolve os motivos um a um
  ("chuva 6 mm ≥ 2 mm ✓", "clima informado chuva, regra pede
  ensolarado ✗"), ordenadas por prioridade.
- **Simulação do dia**: as mesmas regras avaliadas em vários momentos
  declarados (06:00 chovendo em casa, 12:00 ausente, 17:45 sol…),
  com contagem de disparos e a primeira hora de cada regra — para
  enxergar o dia inteiro antes de confiar numa regra nova.
- **Validação honesta**: hora malformada, clima desconhecido, id
  duplicado, evento com fim antes do início — tudo vira erro claro,
  nunca disparo silencioso errado.

## Demo (saída real, determinística e offline)

```console
$ ./bin/ara688 demo
ARA 688 — Gatilhos Contextuais · estação meteorológica caseira
Contexto fictício: seg 07:10 · chuva, 18 °C, chuva 6 mm · presença: Thiago

3 de 5 regras dispararam às 07:10 de seg:
  ⚡ [90] Sair na chuva → lembrar o guarda-chuva e sair 10 min antes
      ✓ hora: agora 07:10, janela 06:00–09:00
      ✓ chuva_min: chuva 6 mm ≥ 2 mm
      ✓ presenca: presença: em casa (Thiago); regra pede casa
  · [80] Casa vazia → apagar as luzes e baixar as persianas
      ✗ presenca: presença: em casa (Thiago); regra pede ausente
  ⚡ [70] Manhã fria → ligar o aquecedor da sala por 30 min
      ✓ temperatura_max: 18 °C ≤ 19 °C
      ✓ presenca: presença: em casa (Thiago); regra pede casa
  ⚡ [60] Antes do trabalho → abrir o bloco de foco e silenciar notificações
      ✓ hora: agora 07:10, janela 05:00–10:00
      ✓ dia_semana: hoje é seg, regra vale em seg/ter/qua/qui/sex
      ✓ agenda: agenda tem Reunião de trabalho às 09:00
      ✓ agenda_livre: agenda livre nas próximas 1 h
  · [40] Dia de sol → regar as plantas da varanda
      ✗ clima: clima informado chuva, regra pede ensolarado
      ✗ chuva_max: chuva 6 mm ≤ 0,5 mm
      ✓ presenca: presença: em casa (Thiago); regra pede casa

Simulação do dia (mesmas regras, momentos declarados):
  06:00 → guarda-chuva, aquecer-sala, bloco-de-foco
  08:30 → modo-ausente
  12:00 → modo-ausente
  17:45 → regar-plantas
  22:00 → nenhuma regra

6 disparos em 5 momentos simulados do dia. Tudo local: clima, agenda e presença são os que você informa — nada é buscado fora da máquina.
```

![Quadro de pinos da simulação do dia](assets/grafico.svg)

## Como rodar

Requer Go 1.22+ (só biblioteca padrão, zero dependências):

```sh
./bin/ara688 demo                                   # ensaio offline
./bin/ara688 avaliar exemplo/contexto-exemplo.json  # regras + explicação (JSON)
./bin/ara688 simular exemplo/contexto-exemplo.json  # o dia inteiro (JSON)
./bin/ara688 serve                                  # estação em http://127.0.0.1:6880
./bin/ara688 grafico assets/grafico.svg             # quadro de pinos SVG
./bin/ara688 --version
make check                                          # testes + demo + gráfico byte a byte
```

Na estação web, os controles da caderneta de observações (hora,
temperatura, chuva, céu, presença, dia) movem os ponteiros do
relógio, a agulha do barômetro e a coluna do termômetro; o JSON de
regras/agenda/simulação é editável na própria página.

## Formato de entrada

Veja [`exemplo/contexto-exemplo.json`](exemplo/contexto-exemplo.json):
um objeto com `contexto` (`hora`, `dia_semana`, `clima`, `agenda`,
`presenca`), `regras` (cada uma com `id`, `nome`, `acao`,
`prioridade` e `condicoes`) e, opcionalmente, `simulacao` (lista de
momentos com `hora`, `clima` e `presenca`).

## API local

Servidor só em `127.0.0.1:6880`, sem rede externa:

| Rota | O que faz |
|---|---|
| `GET /` | a estação meteorológica caseira |
| `GET /api/health` | `{"ok":true,"agente":"ara688","porta":6880}` |
| `GET /api/demo` | avaliação + simulação do contexto fictício |
| `POST /api/avaliar` | corpo = entrada JSON → regras disparadas com motivos |
| `POST /api/simular` | corpo = entrada JSON com `simulacao` → o dia simulado |

## Testes

```sh
go vet ./... && go test ./... -count=1   # 11 testes
```

Cobrem o núcleo (disparos da demo, explicação por condição, janela
que atravessa a meia-noite, agenda livre, simulação do dia,
validação), a determinística da demo/gráfico e o servidor
(health, página sem rede externa, demo, POSTs e erros 400/404/405).

## Privacidade

Local e privado por construção: o servidor escuta só em
`127.0.0.1`, não há telemetria, CDN nem fonte externa, e o agente
**não** consulta previsão do tempo, **não** lê sua agenda real e
**não** detecta presença — ele trabalha apenas com o JSON que você
entrega. As ações são textos que você escreve; nada é executado.

## Licença

MIT — veja [LICENSE](LICENSE). Copyright (c) 2026 allyxzs.
