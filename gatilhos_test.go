package main

import (
	"strings"
	"testing"
)

func TestDemoDisparaEsperadas(t *testing.T) {
	av := Avaliar(entradaDemo())
	esperadas := []string{"guarda-chuva", "aquecer-sala", "bloco-de-foco"}
	if strings.Join(av.Disparadas, ",") != strings.Join(esperadas, ",") {
		t.Fatalf("disparadas = %v, esperava %v", av.Disparadas, esperadas)
	}
}

func TestExplicacaoPorCondicao(t *testing.T) {
	av := Avaliar(entradaDemo())
	for _, r := range av.Resultados {
		if r.ID == "regar-plantas" {
			if r.Disparou {
				t.Fatal("regar-plantas não devia disparar na chuva")
			}
			achouFalha := false
			for _, m := range r.Motivos {
				if !m.OK && m.Condicao == "clima" {
					achouFalha = true
				}
			}
			if !achouFalha {
				t.Fatalf("motivos sem a falha de clima: %+v", r.Motivos)
			}
		}
		if len(r.Motivos) == 0 {
			t.Fatalf("regra %s sem explicação", r.ID)
		}
	}
}

func TestJanelaAtravessaMeiaNoite(t *testing.T) {
	if !dentroDaJanela(23*60, 22*60, 6*60) || !dentroDaJanela(5*60, 22*60, 6*60) {
		t.Fatal("janela noturna devia conter 23h e 5h")
	}
	if dentroDaJanela(12*60, 22*60, 6*60) {
		t.Fatal("janela noturna não devia conter meio-dia")
	}
	if dentroDaJanela(9*60, 6*60, 9*60) {
		t.Fatal("fim da janela é exclusivo")
	}
}

func TestSimulacaoDoDia(t *testing.T) {
	sim := SimularDia(entradaDemo())
	if len(sim.Momentos) != 5 {
		t.Fatalf("momentos = %d, esperava 5", len(sim.Momentos))
	}
	porHora := map[string][]string{}
	for _, m := range sim.Momentos {
		porHora[m.Hora] = m.Disparadas
	}
	if !contem(porHora["08:30"], "modo-ausente") {
		t.Fatalf("08:30 devia disparar modo-ausente: %v", porHora["08:30"])
	}
	if !contem(porHora["17:45"], "regar-plantas") {
		t.Fatalf("17:45 ensolarado devia regar: %v", porHora["17:45"])
	}
	for _, c := range sim.Contagem {
		if c.ID == "modo-ausente" && (c.Vezes != 2 || c.PrimeiraHora != "08:30") {
			t.Fatalf("contagem modo-ausente = %+v", c)
		}
	}
}

func TestValidacao(t *testing.T) {
	casos := []string{
		`{"contexto":{"hora":"25:00","dia_semana":"seg","clima":{"condicao":"chuva","temperatura_c":18,"chuva_mm":1,"umidade_pct":50},"presenca":{"em_casa":true}},"regras":[{"id":"a","acao":"x","condicoes":{}}]}`,
		`{"contexto":{"hora":"07:00","dia_semana":"seg","clima":{"condicao":"granizo","temperatura_c":18,"chuva_mm":1,"umidade_pct":50},"presenca":{"em_casa":true}},"regras":[{"id":"a","acao":"x","condicoes":{}}]}`,
		`{"contexto":{"hora":"07:00","dia_semana":"seg","clima":{"condicao":"chuva","temperatura_c":18,"chuva_mm":1,"umidade_pct":50},"presenca":{"em_casa":true}},"regras":[{"id":"a","acao":"x","condicoes":{}},{"id":"a","acao":"y","condicoes":{}}]}`,
		`{"contexto":{"hora":"07:00","dia_semana":"seg","clima":{"condicao":"chuva","temperatura_c":18,"chuva_mm":1,"umidade_pct":50},"presenca":{"em_casa":true}},"regras":[]}`,
		`{"contexto":{"hora":"07:00","dia_semana":"seg","clima":{"condicao":"chuva","temperatura_c":18,"chuva_mm":1,"umidade_pct":50},"presenca":{"em_casa":true}},"regras":[{"id":"a","acao":"x","condicoes":{"presenca":"talvez"}}]}`,
	}
	for i, c := range casos {
		if _, err := analisarEntrada([]byte(c)); err == nil {
			t.Fatalf("caso %d devia falhar", i)
		}
	}
}

func TestAgendaLivre(t *testing.T) {
	e := entradaDemo()
	e.Contexto.Hora = "08:30" // reunião às 09:00, dentro de 1h
	av := Avaliar(e)
	for _, r := range av.Resultados {
		if r.ID == "bloco-de-foco" && r.Disparou {
			t.Fatal("bloco-de-foco não devia disparar com evento em 30 min")
		}
	}
}

func TestDemoDeterministica(t *testing.T) {
	if rodarDemo() != rodarDemo() {
		t.Fatal("demo não é determinística")
	}
	if graficoSVG() != graficoSVG() {
		t.Fatal("grafico não é determinístico")
	}
	if !strings.Contains(rodarDemo(), "guarda-chuva") &&
		!strings.Contains(rodarDemo(), "Sair na chuva") {
		t.Fatal("demo sem a regra da chuva")
	}
}
