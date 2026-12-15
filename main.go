package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

const versao = "1.0.0"

const ajuda = `ARA 688 — Gatilhos Contextuais
Fluxos disparados por hora, clima, agenda e presença — na estação
meteorológica caseira, sem buscar nada fora da sua máquina.

Uso:
  ara688 demo                          ensaio determinístico offline (contexto fictício)
  ara688 avaliar <arquivo.json>        avalia as regras e explica cada condição
  ara688 simular <arquivo.json>        simula o dia nos momentos declarados
  ara688 serve [porta]                 estação web em http://127.0.0.1:6880
  ara688 grafico [arquivo]             quadro SVG da simulação da demo
                                       (padrão: assets/grafico.svg)
  ara688 --version                     mostra a versão
  ara688 help                          esta ajuda

O clima, a agenda e a presença são os que você informa no JSON —
nenhum serviço externo é consultado e nenhuma ação real é executada:
o agente diz o que dispararia, e por quê.
`

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		io.WriteString(os.Stdout, ajuda)
		return
	}
	switch args[0] {
	case "help", "-h", "--help", "ajuda":
		io.WriteString(os.Stdout, ajuda)
	case "versao", "--version", "-v":
		fmt.Printf("ARA 688 Gatilhos Contextuais %s\n", versao)
	case "demo":
		fmt.Print(rodarDemo())
	case "avaliar", "simular":
		if err := comandoArquivo(args[0], args[1:]); err != nil {
			falhar(err)
		}
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		if err := os.WriteFile(destino, []byte(graficoSVG()), 0o644); err != nil {
			falhar(err)
		}
		fmt.Printf("gráfico gravado em %s\n", destino)
	case "serve", "servir":
		porta := portaPadrao
		if len(args) > 1 {
			var p int
			if _, err := fmt.Sscanf(args[1], "%d", &p); err != nil || p < 1 || p > 65535 {
				fmt.Fprintln(os.Stderr, "erro: porta inválida:", args[1])
				os.Exit(2)
			}
			porta = p
		}
		if err := servir(porta); err != nil {
			falhar(err)
		}
	default:
		fmt.Fprintf(os.Stderr, "comando desconhecido: %s\n\n%s", args[0], ajuda)
		os.Exit(2)
	}
}

func falhar(err error) {
	fmt.Fprintln(os.Stderr, "erro:", err)
	os.Exit(1)
}

func comandoArquivo(comando string, args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("informe o arquivo JSON (ex.: exemplo/contexto-exemplo.json)")
	}
	dados, err := os.ReadFile(args[0])
	if err != nil {
		return err
	}
	e, err := analisarEntrada(dados)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if comando == "simular" {
		if len(e.Simulacao) == 0 {
			return fmt.Errorf("o arquivo não traz a lista \"simulacao\" com os momentos do dia")
		}
		return enc.Encode(SimularDia(e))
	}
	return enc.Encode(Avaliar(e))
}
