package main

import (
	"html/template"
	"net/http"
	backend "power4/power4"
	"strconv"
)

type Joueur struct {
	Nom         string
	ClasseJeton string
}

func Home(game backend.Game) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tmpl, err := template.ParseFiles("./pages/welcome.html")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		tmpl.Execute(w, game)
	}

}

func PlayHandler(game backend.Game) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		p1 := r.FormValue("player1")
		p2 := r.FormValue("player2")
		//diff := r.FormValue("difficulty")
		game.Players[0].Name = p1
		game.Players[1].Name = p2

		//game.PlayMove(col)
		//http.Redirect(w, r, "/game", http.StatusSeeOther)
		tmpl, err := template.ParseFiles("./pages/game.html")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		tmpl.Execute(w, game)
	}
}

func StartHandler(game backend.Game) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		colStr := r.FormValue("/start")
		col, err := strconv.Atoi(colStr)
		if err != nil {
			http.Error(w, "Colonne invalide", http.StatusBadRequest)
			return
		}
		game.PlayMove(col)
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

func RematchHandler(game backend.Game) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		game.Reset()
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}
func DrawHandler(game backend.Game) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		game.Reset()
	}
}

func main() {

	game := backend.NewGame(6, 7)

	http.HandleFunc("/", Home(game))
	http.HandleFunc("/play", PlayHandler(game))
	http.HandleFunc("/rematch", RematchHandler(game))
	http.HandleFunc("/start", StartHandler(game))

	fs := http.FileServer(http.Dir("static/"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	http.ListenAndServe(":8080", nil)
}
