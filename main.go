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
}

/*
* Launches the game.
*/
func main() {
    tmpl := template.Must(template.ParseFiles("power.html")) // template init from power.html
    http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { // home page
        data := PageData{
            PageTitle: "Power4",
            Header: "Welcome to Power 4",
            Caption: "Game grid",
        }
        tmpl.Execute(w, data) // generate page
    })
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static")))) // get local directory "static"
	http.Handle("/img/", http.StripPrefix("/img/", http.FileServer(http.Dir("img")))) // get local directory "img"
	http.ListenAndServe(":8080", nil) // start server on port 8080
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
