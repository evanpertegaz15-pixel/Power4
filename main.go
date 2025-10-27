package main

import (
	"net/http"
	//"ioutil"
	"html/template"
    "strconv"
)

// Data of the website.
type PageData struct {
    PageTitle string
    Header  string
    PlayerTurn  int
    Caption string
    Grid    GridData
}

// Data of the game grid.
type GridData struct {
    Grid    []GridRow
}

// Data of a game grid's row.
type GridRow struct {
    Row []GridColumn
}

// Data of a game row's column.
type GridColumn struct {
    ColumnContent   template.HTML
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
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static")))) // get local directory "static"
	http.Handle("/img/", http.StripPrefix("/img/", http.FileServer(http.Dir("img")))) // get local directory "img"
	http.ListenAndServe(":8080", nil) // start server on port 8080
}

/*
* Generates home page.
*/
func handlerHome(w http.ResponseWriter, r *http.Request) {
    tmpl := template.Must(template.ParseFiles("power.html")) // template init from power.html
    grid := makeGrid()
    page := PageData{
        PageTitle: "Power4",
        Header: "Welcome to Power 4",
        PlayerTurn: 1,
        Caption: "Game grid",
        Grid: grid,
    }
    tmpl.Execute(w, page) // generate page
}

/*
* Generates form.
*/
func handlerForm(w http.ResponseWriter, r *http.Request) {
    tmpl := template.Must(template.ParseFiles("power.html"))
    playerTurnForm := r.FormValue("playerTurn") // gets the value in the form named "playerTurn", returns a string
    playerTurn, err := strconv.Atoi(playerTurnForm) // converts the string to an int
    if (err != nil) || ((playerTurn != 1) && (playerTurn != 2)) { // sets a default value
        playerTurn = 1
    }
    nextPlayer := 2
    if playerTurn == 2 {
        nextPlayer = 1
    }
    grid := makeGrid()
    if r.Method == http.MethodPost {
        reset := r.FormValue("reset") //search for the element with name "reset"
        if reset == "true" { //if value of reset is true, if it's clicked
            grid = makeGrid()
        }
    }
    page := PageData{
        PageTitle: "Power4",
        Header: "Welcome to Power 4",
        PlayerTurn: nextPlayer,
        Caption: "Game grid",
        Grid: grid,
    }
    tmpl.Execute(w, page)
}

/*
* Creates an empty grid.
*/
func makeGrid() GridData {
    grid := GridData{
        Grid: []GridRow{
            {Row: []GridColumn{{"&nbsp;"}, {"&nbsp;"}, {"&nbsp;"}, {"&nbsp;"}, {"&nbsp;"}, {"&nbsp;"}, {"&nbsp;"}}},
            {Row: []GridColumn{{"&nbsp;"}, {"&nbsp;"}, {"&nbsp;"}, {"&nbsp;"}, {"&nbsp;"}, {"&nbsp;"}, {"&nbsp;"}}},
            {Row: []GridColumn{{"&nbsp;"}, {"&nbsp;"}, {"&nbsp;"}, {"&nbsp;"}, {"&nbsp;"}, {"&nbsp;"}, {"&nbsp;"}}},
            {Row: []GridColumn{{"&nbsp;"}, {"&nbsp;"}, {"&nbsp;"}, {"&nbsp;"}, {"&nbsp;"}, {"&nbsp;"}, {"&nbsp;"}}},
            {Row: []GridColumn{{"&nbsp;"}, {"&nbsp;"}, {"&nbsp;"}, {"&nbsp;"}, {"&nbsp;"}, {"&nbsp;"}, {"&nbsp;"}}},
            {Row: []GridColumn{{"&nbsp;"}, {"&nbsp;"}, {"&nbsp;"}, {"&nbsp;"}, {"&nbsp;"}, {"&nbsp;"}, {"&nbsp;"}}},
        },
    }
    return grid
}

/*
* Inserts a token at given coordinates.
*/
func insertToken(coordinates int) {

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
