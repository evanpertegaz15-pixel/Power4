package main

import (
	"net/http"
	//"ioutil"
	"html/template"
)

// Data of the website.
type PageData struct {
    PageTitle string
    Header  string
    Caption string
    Grid    []GridData
}

// Data of the game grid.
type GridData struct {
    RowContent string
}

// Data of a player.
type PlayerData struct {
    PlayerNb    int
    IsTurn  bool
}

/*
* Launches the game.
*/
func main() {
    http.HandleFunc("/", handlerHome)
    http.HandleFunc("/play", handlerForm)
    http.HandleFunc("/reset", handlerReset)
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static")))) // get local directory "static"
	http.Handle("/img/", http.StripPrefix("/img/", http.FileServer(http.Dir("img")))) // get local directory "img"
	http.ListenAndServe(":8080", nil) // start server on port 8080
}

/*
* Generates home page.
*/
func handlerHome(w http.ResponseWriter, r *http.Request) {
    tmpl := template.Must(template.ParseFiles("power.html")) // template init from power.html
    grid := []GridData{
        {"&nbsp;a"},
        {"&nbsp;a"},
        {"&nbsp;a"},
        {"&nbsp;a"},
        {"&nbsp;a"},
        {"&nbsp;a"},
    }
    page := PageData{
        PageTitle: "Power4",
        Header: "Welcome to Power 4",
        Caption: "Game grid",
        Grid: grid,
    }
    tmpl.Execute(w, page) // generate page
}

/*
* Generates form.
*/
func handlerForm(w http.ResponseWriter, r *http.Request) {

}

/*
*
*/
func handlerReset(w http.ResponseWriter, r *http.Request) {

}

/*
* Inserts a token at given coordinates.
*/
func insertToken(coordinates int) {

}

/*
* Resets the grid.
*/
func resetGrid() {
    handlerReset()
}

/*
* Checks whose player should play.
*/
func playerTurn() {

}

/*
* Reloads the page.
*/
func reloadPage() {

}

/*
* Checks if there is a winner.
*/
func checkWin() {

}

/*
* Checks if there is a draw.
*/
func checkDraw() {

}
