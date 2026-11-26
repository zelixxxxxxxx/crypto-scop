package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"

	"cryptoscope/services"
)

func main() {

	// Fichiers CSS, JavaScript et images
	http.Handle(
		"/static/",
		http.StripPrefix(
			"/static/",
			http.FileServer(http.Dir("static")),
		),
	)

	// Route des prix des cryptomonnaies
	http.HandleFunc("/api/markets", func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodGet {
			http.Error(w, "Methode non autorisee", http.StatusMethodNotAllowed)
			return
		}

		cryptos, err := services.GetCryptos()

		if err != nil {
			log.Println("Erreur API markets :", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(cryptos)
	})

	// Route de l'historique Bitcoin
	http.HandleFunc("/api/history", func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodGet {
			http.Error(w, "Methode non autorisee", http.StatusMethodNotAllowed)
			return
		}

		history, err := services.GetBitcoinHistory()

		if err != nil {
			log.Println("Erreur API history :", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(history)
	})

	// Route des analyses
	http.HandleFunc("/api/analysis", func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodGet {
			http.Error(w, "Methode non autorisee", http.StatusMethodNotAllowed)
			return
		}

		// Récupération des cryptomonnaies
		cryptos, err := services.GetCryptos()

		if err != nil {
			log.Println("Erreur récupération cryptos :", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// Récupération de l'historique Bitcoin
		history, err := services.GetBitcoinHistory()

		if err != nil {
			log.Println("Erreur récupération historique :", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// Génération des analyses
		analyses := services.GenerateAnalysis(cryptos, *history)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(analyses)
	})

	// Page d'accueil
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {

		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		tmpl, err := template.ParseFiles("templates/index.html")

		if err != nil {
			log.Println("Erreur template :", err)
			http.Error(w, "Erreur de chargement", http.StatusInternalServerError)
			return
		}

		err = tmpl.Execute(w, nil)

		if err != nil {
			log.Println("Erreur affichage :", err)
		}
	})

	fmt.Println("CryptoScope lance sur http://localhost:8080")

	log.Fatal(http.ListenAndServe(":8080", nil))
}
