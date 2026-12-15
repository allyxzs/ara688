package main

import (
	"fmt"
	"html"
	"strings"
)

// graficoSVG desenha o quadro da estação: cada regra é uma fileira de
// pinos sobre a régua de horas da simulação da demo; pino aceso =
// disparou naquele momento. Determinístico byte a byte.
func graficoSVG() string {
	e := entradaDemo()
	sim := SimularDia(e)
	// Regras na ordem de prioridade da avaliação.
	ordem := Avaliar(e).Resultados

	const (
		largura = 960
		altura  = 440
		x0      = 250
		x1      = 900
		yTopo   = 120
		passoY  = 52
	)
	xDaHora := func(hora string) float64 {
		m, _ := minutos(hora)
		return float64(x0) + float64(m)/1440*float64(x1-x0)
	}

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-label="Quadro de gatilhos da simulação do dia">`+"\n", largura, altura, largura, altura)
	b.WriteString(`<rect width="960" height="440" fill="#3d2b1a"/>` + "\n")
	b.WriteString(`<rect x="14" y="14" width="932" height="412" rx="16" fill="#f4ead2" stroke="#8a5a33" stroke-width="4"/>` + "\n")
	b.WriteString(`<text x="480" y="52" text-anchor="middle" font-family="Georgia,serif" font-size="26" fill="#4a2f18">ARA 688 — Gatilhos Contextuais</text>` + "\n")
	fmt.Fprintf(&b, `<text x="480" y="78" text-anchor="middle" font-family="monospace" font-size="13" fill="#7a5c3d">simulação do dia da demo · %s · pino aceso = disparou</text>`+"\n", html.EscapeString(sim.Resumo))

	// Régua de horas.
	for h := 0; h <= 24; h += 3 {
		x := xDaHora(fmt.Sprintf("%02d:00", h%24))
		if h == 24 {
			x = x1
		}
		fmt.Fprintf(&b, `<line x1="%.0f" y1="96" x2="%.0f" y2="392" stroke="#d8c49a" stroke-width="1"/>`+"\n", x, x)
		fmt.Fprintf(&b, `<text x="%.0f" y="410" text-anchor="middle" font-family="monospace" font-size="12" fill="#7a5c3d">%02dh</text>`+"\n", x, h)
	}
	// Fileiras de regras.
	for i, r := range ordem {
		y := float64(yTopo + i*passoY)
		fmt.Fprintf(&b, `<text x="232" y="%.0f" text-anchor="end" font-family="Georgia,serif" font-size="15" fill="#4a2f18">%s</text>`+"\n", y+5, html.EscapeString(r.Nome))
		fmt.Fprintf(&b, `<line x1="%d" y1="%.0f" x2="%d" y2="%.0f" stroke="#c9ab7c" stroke-width="2"/>`+"\n", x0, y, x1, y)
		for _, m := range sim.Momentos {
			aceso := false
			for _, id := range m.Disparadas {
				if id == r.ID {
					aceso = true
				}
			}
			x := xDaHora(m.Hora)
			if aceso {
				fmt.Fprintf(&b, `<circle cx="%.0f" cy="%.0f" r="11" fill="#e8a13a" stroke="#8a5a33" stroke-width="2"/>`+"\n", x, y)
				fmt.Fprintf(&b, `<text x="%.0f" y="%.0f" text-anchor="middle" font-size="12" fill="#4a2f18">⚡</text>`+"\n", x, y+4)
			} else {
				fmt.Fprintf(&b, `<circle cx="%.0f" cy="%.0f" r="5" fill="#e5d7b8" stroke="#b99b6b" stroke-width="1"/>`+"\n", x, y)
			}
		}
	}
	b.WriteString("</svg>\n")
	return b.String()
}
