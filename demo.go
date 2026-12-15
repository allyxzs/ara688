package main

import (
	_ "embed"
	"fmt"
	"strings"
)

// A demo usa o contexto fictício de exemplo/contexto-exemplo.json,
// embutido no binário: segunda 07:10, chuva informada, Thiago em casa.
// Nenhum dado real, nenhum clima buscado fora — valores fixos.

//go:embed exemplo/contexto-exemplo.json
var exemploJSON []byte

func entradaDemo() *Entrada {
	e, err := analisarEntrada(exemploJSON)
	if err != nil {
		panic("exemplo inválido: " + err.Error())
	}
	return e
}

func rodarDemo() string {
	e := entradaDemo()
	av := Avaliar(e)
	sim := SimularDia(e)
	var b strings.Builder
	b.WriteString("ARA 688 — Gatilhos Contextuais · estação meteorológica caseira\n")
	fmt.Fprintf(&b, "Contexto fictício: %s %s · %s, %s °C, chuva %s mm · presença: %s\n\n",
		e.Contexto.DiaSemana, e.Contexto.Hora, e.Contexto.Clima.Condicao,
		numero(e.Contexto.Clima.TemperaturaC), numero(e.Contexto.Clima.ChuvaMM),
		strings.Join(e.Contexto.Presenca.Pessoas, ", "))
	fmt.Fprintf(&b, "%s:\n", av.Resumo)
	for _, r := range av.Resultados {
		marca := "·"
		if r.Disparou {
			marca = "⚡"
		}
		fmt.Fprintf(&b, "  %s [%d] %s → %s\n", marca, r.Prioridade, r.Nome, r.Acao)
		for _, m := range r.Motivos {
			ok := "✓"
			if !m.OK {
				ok = "✗"
			}
			fmt.Fprintf(&b, "      %s %s: %s\n", ok, m.Condicao, m.Detalhe)
		}
	}
	b.WriteString("\nSimulação do dia (mesmas regras, momentos declarados):\n")
	for _, m := range sim.Momentos {
		quais := "nenhuma regra"
		if len(m.Disparadas) > 0 {
			quais = strings.Join(m.Disparadas, ", ")
		}
		fmt.Fprintf(&b, "  %s → %s\n", m.Hora, quais)
	}
	fmt.Fprintf(&b, "\n%s. Tudo local: clima, agenda e presença são os que você informa — nada é buscado fora da máquina.\n", sim.Resumo)
	return b.String()
}
