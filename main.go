package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// --- ESTADO GLOBAL ---
var saldoGlobal float64 = 15500.00

// --- ESTRUTURAS ---
type Jogo struct {
	ID     int    `json:"id"`
	Nome   string `json:"nome"`
	Placar string `json:"placar"`
}

type ApiResponse struct {
	Saldo string `json:"saldo"`
	Moeda string `json:"moeda"`
	Jogos []Jogo `json:"jogos"`
}

func main() {
	// 1. Servir Front-end
	http.Handle("/", http.FileServer(http.Dir("./")))

	// 2. Rota da API (Web App)
	http.HandleFunc("/api/dados", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		// Envia o saldo global atualizado para o site
		dados := ApiResponse{
			Saldo: fmt.Sprintf("%.2f", saldoGlobal),
			Moeda: "Kz",
			Jogos: []Jogo{
				{ID: 100, Nome: "Real Madrid vs Barça (LIVE)", Placar: "1 - 1"},
				{ID: 101, Nome: "Petro vs Interclube (LIVE)", Placar: "2 - 1"},
			},
		}
		json.NewEncoder(w).Encode(dados)
	})

	// 3. Rota USSD (Com o Fix de Desconto)
	http.HandleFunc("/ussd", func(w http.ResponseWriter, r *http.Request) {
		// Tenta ler do Body (POST)
		r.ParseForm()
		userInput := r.FormValue("text")

		// Se o Body falhar, tenta ler da URL (Query String)
		if userInput == "" {
			userInput = r.URL.Query().Get("text")
		}

		phone := r.FormValue("phoneNumber")
		if phone == "" {
			phone = r.URL.Query().Get("phoneNumber")
		}

		// LOG DE MONITORAMENTO - Essencial para a Micro1
		fmt.Printf("\n[USSD] Recebido -> Texto: '%s' | Phone: '%s'", userInput, phone)

		w.Header().Set("Content-Type", "text/plain")
		var response string

		switch userInput {
		case "1": // LÓGICA DE DESCONTO REAL
			if saldoGlobal >= 500 {
				saldoGlobal -= 500
				fmt.Printf(" | [FINANCEIRO] Descontado! Novo saldo: %.2f\n", saldoGlobal)
				response = fmt.Sprintf("END Aposta Registada! ✅\nNovo Saldo: %.2f Kz", saldoGlobal)
			} else {
				fmt.Printf(" | [AVISO] Saldo insuficiente.\n")
				response = "END Saldo insuficiente para apostar."
			}
		case "2":
			response = "END Jogos: Petro vs Sagrada (LIVE)"
		default: // MENU INICIAL
			fmt.Printf(" | [INFO] Menu Inicial exibido.\n")
			response = fmt.Sprintf("CON Elefante Bet 🐘\nSaldo: %.2f Kz\n1. Apostar 500 Kz\n2. Ver Jogos\n0. Sair", saldoGlobal)
		}

		fmt.Fprint(w, response)
	})

	// --- INICIAR SERVIDOR ---
	port := "7860"
	fmt.Printf("\n==========================================")
	fmt.Printf("\n🐘 ELEFANTE BET BACKEND - ONLINE")
	fmt.Printf("\n🚀 URL: http://localhost:%s", port)
	fmt.Printf("\n==========================================\n")

	http.ListenAndServe(":"+port, nil)
}
