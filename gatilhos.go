package main

// Núcleo do ARA 688 — Gatilhos Contextuais.
//
// Regras locais avaliadas contra um contexto informado pelo usuário
// (hora, clima, agenda e presença). Nada é buscado fora da máquina:
// o clima é o que você declara, a agenda é a que você cola, a presença
// é a que você marca. A avaliação é determinística e cada regra
// devolve a explicação condição a condição — disparou ou não, e por quê.

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

type Clima struct {
	Condicao     string  `json:"condicao"`
	TemperaturaC float64 `json:"temperatura_c"`
	ChuvaMM      float64 `json:"chuva_mm"`
	UmidadePct   float64 `json:"umidade_pct"`
}

type Evento struct {
	Titulo string `json:"titulo"`
	Inicio string `json:"inicio"`
	Fim    string `json:"fim"`
}

type Presenca struct {
	EmCasa  bool     `json:"em_casa"`
	Pessoas []string `json:"pessoas"`
}

type Contexto struct {
	Hora      string   `json:"hora"`
	DiaSemana string   `json:"dia_semana"`
	Clima     Clima    `json:"clima"`
	Agenda    []Evento `json:"agenda"`
	Presenca  Presenca `json:"presenca"`
}

type Condicoes struct {
	HoraEntre                 []string `json:"hora_entre,omitempty"`
	Dias                      []string `json:"dias,omitempty"`
	ClimaCondicoes            []string `json:"clima_condicoes,omitempty"`
	TempMinC                  *float64 `json:"temp_min_c,omitempty"`
	TempMaxC                  *float64 `json:"temp_max_c,omitempty"`
	ChuvaMinMM                *float64 `json:"chuva_min_mm,omitempty"`
	ChuvaMaxMM                *float64 `json:"chuva_max_mm,omitempty"`
	Presenca                  string   `json:"presenca,omitempty"` // "casa", "ausente" ou ""
	AgendaContem              string   `json:"agenda_contem,omitempty"`
	SemEventoNasProximasHoras *float64 `json:"sem_evento_nas_proximas_horas,omitempty"`
}

type Regra struct {
	ID         string    `json:"id"`
	Nome       string    `json:"nome"`
	Acao       string    `json:"acao"`
	Prioridade int       `json:"prioridade"`
	Condicoes  Condicoes `json:"condicoes"`
}

// Momento é um retrato do dia para a simulação (agenda e dia da semana
// vêm do contexto principal).
type Momento struct {
	Hora     string   `json:"hora"`
	Clima    Clima    `json:"clima"`
	Presenca Presenca `json:"presenca"`
}

type Entrada struct {
	Contexto  Contexto  `json:"contexto"`
	Regras    []Regra   `json:"regras"`
	Simulacao []Momento `json:"simulacao,omitempty"`
}

type Motivo struct {
	Condicao string `json:"condicao"`
	OK       bool   `json:"ok"`
	Detalhe  string `json:"detalhe"`
}

type ResultadoRegra struct {
	ID         string   `json:"id"`
	Nome       string   `json:"nome"`
	Acao       string   `json:"acao"`
	Prioridade int      `json:"prioridade"`
	Disparou   bool     `json:"disparou"`
	Motivos    []Motivo `json:"motivos"`
}

type Avaliacao struct {
	Hora       string           `json:"hora"`
	DiaSemana  string           `json:"dia_semana"`
	Resumo     string           `json:"resumo"`
	Disparadas []string         `json:"disparadas"`
	Resultados []ResultadoRegra `json:"resultados"`
}

type MomentoAvaliado struct {
	Hora       string   `json:"hora"`
	Disparadas []string `json:"disparadas"`
}

type ContagemRegra struct {
	ID           string `json:"id"`
	Vezes        int    `json:"vezes"`
	PrimeiraHora string `json:"primeira_hora,omitempty"`
}

type SimulacaoDia struct {
	Momentos []MomentoAvaliado `json:"momentos"`
	Contagem []ContagemRegra   `json:"contagem"`
	Resumo   string            `json:"resumo"`
}

var diasValidos = map[string]bool{
	"seg": true, "ter": true, "qua": true, "qui": true,
	"sex": true, "sab": true, "dom": true,
}

var condicoesValidas = map[string]bool{
	"ensolarado": true, "nublado": true, "chuva": true,
	"tempestade": true, "nevoa": true, "neve": true,
}

// minutos converte "HH:MM" em minutos desde a meia-noite.
func minutos(hora string) (int, error) {
	partes := strings.Split(hora, ":")
	if len(partes) != 2 {
		return 0, fmt.Errorf("hora %q inválida (use HH:MM)", hora)
	}
	h, errH := strconv.Atoi(partes[0])
	m, errM := strconv.Atoi(partes[1])
	if errH != nil || errM != nil || h < 0 || h > 23 || m < 0 || m > 59 ||
		len(partes[0]) != 2 || len(partes[1]) != 2 {
		return 0, fmt.Errorf("hora %q inválida (use HH:MM)", hora)
	}
	return h*60 + m, nil
}

func numero(v float64) string {
	return strings.Replace(strconv.FormatFloat(v, 'f', -1, 64), ".", ",", 1)
}

func validarClima(c Clima, onde string) error {
	if !condicoesValidas[c.Condicao] {
		return fmt.Errorf("%s: condição de clima %q desconhecida (ensolarado, nublado, chuva, tempestade, nevoa, neve)", onde, c.Condicao)
	}
	if c.TemperaturaC < -30 || c.TemperaturaC > 60 {
		return fmt.Errorf("%s: temperatura_c %s fora da faixa -30..60", onde, numero(c.TemperaturaC))
	}
	if c.ChuvaMM < 0 {
		return fmt.Errorf("%s: chuva_mm não pode ser negativa", onde)
	}
	if c.UmidadePct < 0 || c.UmidadePct > 100 {
		return fmt.Errorf("%s: umidade_pct fora da faixa 0..100", onde)
	}
	return nil
}

func validarEntrada(e *Entrada) error {
	ctx := e.Contexto
	if _, err := minutos(ctx.Hora); err != nil {
		return fmt.Errorf("contexto: %w", err)
	}
	if !diasValidos[ctx.DiaSemana] {
		return fmt.Errorf("contexto: dia_semana %q inválido (seg..dom)", ctx.DiaSemana)
	}
	if err := validarClima(ctx.Clima, "contexto"); err != nil {
		return err
	}
	for _, ev := range ctx.Agenda {
		ini, err := minutos(ev.Inicio)
		if err != nil {
			return fmt.Errorf("agenda %q: %w", ev.Titulo, err)
		}
		fim, err := minutos(ev.Fim)
		if err != nil {
			return fmt.Errorf("agenda %q: %w", ev.Titulo, err)
		}
		if fim <= ini {
			return fmt.Errorf("agenda %q: fim precisa ser depois do início", ev.Titulo)
		}
	}
	if len(e.Regras) == 0 {
		return fmt.Errorf("informe ao menos uma regra")
	}
	vistos := map[string]bool{}
	for _, r := range e.Regras {
		if r.ID == "" || r.Acao == "" {
			return fmt.Errorf("cada regra precisa de id e acao")
		}
		if vistos[r.ID] {
			return fmt.Errorf("id de regra duplicado: %q", r.ID)
		}
		vistos[r.ID] = true
		c := r.Condicoes
		if len(c.HoraEntre) != 0 {
			if len(c.HoraEntre) != 2 {
				return fmt.Errorf("regra %q: hora_entre precisa de [início, fim]", r.ID)
			}
			for _, h := range c.HoraEntre {
				if _, err := minutos(h); err != nil {
					return fmt.Errorf("regra %q: %w", r.ID, err)
				}
			}
		}
		for _, d := range c.Dias {
			if !diasValidos[d] {
				return fmt.Errorf("regra %q: dia %q inválido", r.ID, d)
			}
		}
		for _, cc := range c.ClimaCondicoes {
			if !condicoesValidas[cc] {
				return fmt.Errorf("regra %q: condição de clima %q desconhecida", r.ID, cc)
			}
		}
		if c.Presenca != "" && c.Presenca != "casa" && c.Presenca != "ausente" {
			return fmt.Errorf("regra %q: presenca deve ser \"casa\" ou \"ausente\"", r.ID)
		}
		if c.TempMinC != nil && c.TempMaxC != nil && *c.TempMinC > *c.TempMaxC {
			return fmt.Errorf("regra %q: temp_min_c maior que temp_max_c", r.ID)
		}
	}
	for _, m := range e.Simulacao {
		if _, err := minutos(m.Hora); err != nil {
			return fmt.Errorf("simulacao: %w", err)
		}
		if err := validarClima(m.Clima, "simulacao "+m.Hora); err != nil {
			return err
		}
	}
	return nil
}

func analisarEntrada(dados []byte) (*Entrada, error) {
	var e Entrada
	dec := json.NewDecoder(strings.NewReader(string(dados)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&e); err != nil {
		return nil, fmt.Errorf("JSON inválido: %w", err)
	}
	if err := validarEntrada(&e); err != nil {
		return nil, err
	}
	return &e, nil
}

// dentroDaJanela aceita janela que atravessa a meia-noite (22:00–06:00).
func dentroDaJanela(agora, ini, fim int) bool {
	if ini <= fim {
		return agora >= ini && agora < fim
	}
	return agora >= ini || agora < fim
}

func contem(lista []string, alvo string) bool {
	for _, v := range lista {
		if v == alvo {
			return true
		}
	}
	return false
}

// avaliarRegra confere cada condição declarada e explica o resultado.
func avaliarRegra(r Regra, ctx Contexto) ResultadoRegra {
	agora, _ := minutos(ctx.Hora)
	c := r.Condicoes
	res := ResultadoRegra{ID: r.ID, Nome: r.Nome, Acao: r.Acao, Prioridade: r.Prioridade, Disparou: true}
	confere := func(condicao string, ok bool, detalhe string) {
		res.Motivos = append(res.Motivos, Motivo{Condicao: condicao, OK: ok, Detalhe: detalhe})
		if !ok {
			res.Disparou = false
		}
	}
	if len(c.HoraEntre) == 2 {
		ini, _ := minutos(c.HoraEntre[0])
		fim, _ := minutos(c.HoraEntre[1])
		confere("hora", dentroDaJanela(agora, ini, fim),
			fmt.Sprintf("agora %s, janela %s–%s", ctx.Hora, c.HoraEntre[0], c.HoraEntre[1]))
	}
	if len(c.Dias) > 0 {
		confere("dia_semana", contem(c.Dias, ctx.DiaSemana),
			fmt.Sprintf("hoje é %s, regra vale em %s", ctx.DiaSemana, strings.Join(c.Dias, "/")))
	}
	if len(c.ClimaCondicoes) > 0 {
		confere("clima", contem(c.ClimaCondicoes, ctx.Clima.Condicao),
			fmt.Sprintf("clima informado %s, regra pede %s", ctx.Clima.Condicao, strings.Join(c.ClimaCondicoes, "/")))
	}
	if c.TempMinC != nil {
		confere("temperatura_min", ctx.Clima.TemperaturaC >= *c.TempMinC,
			fmt.Sprintf("%s °C ≥ %s °C", numero(ctx.Clima.TemperaturaC), numero(*c.TempMinC)))
	}
	if c.TempMaxC != nil {
		confere("temperatura_max", ctx.Clima.TemperaturaC <= *c.TempMaxC,
			fmt.Sprintf("%s °C ≤ %s °C", numero(ctx.Clima.TemperaturaC), numero(*c.TempMaxC)))
	}
	if c.ChuvaMinMM != nil {
		confere("chuva_min", ctx.Clima.ChuvaMM >= *c.ChuvaMinMM,
			fmt.Sprintf("chuva %s mm ≥ %s mm", numero(ctx.Clima.ChuvaMM), numero(*c.ChuvaMinMM)))
	}
	if c.ChuvaMaxMM != nil {
		confere("chuva_max", ctx.Clima.ChuvaMM <= *c.ChuvaMaxMM,
			fmt.Sprintf("chuva %s mm ≤ %s mm", numero(ctx.Clima.ChuvaMM), numero(*c.ChuvaMaxMM)))
	}
	if c.Presenca != "" {
		querCasa := c.Presenca == "casa"
		quem := "ninguém em casa"
		if ctx.Presenca.EmCasa {
			quem = "em casa"
			if len(ctx.Presenca.Pessoas) > 0 {
				quem += " (" + strings.Join(ctx.Presenca.Pessoas, ", ") + ")"
			}
		}
		confere("presenca", ctx.Presenca.EmCasa == querCasa,
			fmt.Sprintf("presença: %s; regra pede %s", quem, c.Presenca))
	}
	if c.AgendaContem != "" {
		achou := ""
		for _, ev := range ctx.Agenda {
			if strings.Contains(strings.ToLower(ev.Titulo), strings.ToLower(c.AgendaContem)) {
				achou = ev.Titulo + " às " + ev.Inicio
				break
			}
		}
		detalhe := fmt.Sprintf("nenhum evento com %q na agenda de hoje", c.AgendaContem)
		if achou != "" {
			detalhe = "agenda tem " + achou
		}
		confere("agenda", achou != "", detalhe)
	}
	if c.SemEventoNasProximasHoras != nil {
		limite := agora + int(*c.SemEventoNasProximasHoras*60)
		proximo := ""
		for _, ev := range ctx.Agenda {
			ini, _ := minutos(ev.Inicio)
			fim, _ := minutos(ev.Fim)
			if fim > agora && ini < limite {
				proximo = ev.Titulo + " (" + ev.Inicio + "–" + ev.Fim + ")"
				break
			}
		}
		detalhe := fmt.Sprintf("agenda livre nas próximas %s h", numero(*c.SemEventoNasProximasHoras))
		if proximo != "" {
			detalhe = "evento próximo: " + proximo
		}
		confere("agenda_livre", proximo == "", detalhe)
	}
	if len(res.Motivos) == 0 {
		res.Motivos = append(res.Motivos, Motivo{Condicao: "sempre", OK: true, Detalhe: "regra sem condições: dispara sempre"})
	}
	return res
}

// Avaliar ordena por prioridade (maior primeiro, desempate pelo id)
// para a saída ser sempre a mesma com a mesma entrada.
func Avaliar(e *Entrada) Avaliacao {
	resultados := make([]ResultadoRegra, 0, len(e.Regras))
	for _, r := range e.Regras {
		resultados = append(resultados, avaliarRegra(r, e.Contexto))
	}
	sort.Slice(resultados, func(i, j int) bool {
		if resultados[i].Prioridade != resultados[j].Prioridade {
			return resultados[i].Prioridade > resultados[j].Prioridade
		}
		return resultados[i].ID < resultados[j].ID
	})
	disparadas := []string{}
	for _, r := range resultados {
		if r.Disparou {
			disparadas = append(disparadas, r.ID)
		}
	}
	resumo := fmt.Sprintf("%d de %d regras dispararam às %s de %s",
		len(disparadas), len(resultados), e.Contexto.Hora, e.Contexto.DiaSemana)
	return Avaliacao{
		Hora: e.Contexto.Hora, DiaSemana: e.Contexto.DiaSemana,
		Resumo: resumo, Disparadas: disparadas, Resultados: resultados,
	}
}

// SimularDia avalia as mesmas regras em cada momento declarado do dia.
func SimularDia(e *Entrada) SimulacaoDia {
	momentos := make([]Momento, len(e.Simulacao))
	copy(momentos, e.Simulacao)
	sort.Slice(momentos, func(i, j int) bool { return momentos[i].Hora < momentos[j].Hora })

	sim := SimulacaoDia{Momentos: []MomentoAvaliado{}}
	contagem := map[string]*ContagemRegra{}
	for _, r := range e.Regras {
		contagem[r.ID] = &ContagemRegra{ID: r.ID}
	}
	total := 0
	for _, m := range momentos {
		ctx := e.Contexto
		ctx.Hora = m.Hora
		ctx.Clima = m.Clima
		ctx.Presenca = m.Presenca
		av := Avaliar(&Entrada{Contexto: ctx, Regras: e.Regras})
		sim.Momentos = append(sim.Momentos, MomentoAvaliado{Hora: m.Hora, Disparadas: av.Disparadas})
		for _, id := range av.Disparadas {
			c := contagem[id]
			c.Vezes++
			total++
			if c.PrimeiraHora == "" {
				c.PrimeiraHora = m.Hora
			}
		}
	}
	ids := make([]string, 0, len(contagem))
	for id := range contagem {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		sim.Contagem = append(sim.Contagem, *contagem[id])
	}
	sim.Resumo = fmt.Sprintf("%d disparos em %d momentos simulados do dia", total, len(momentos))
	return sim
}
