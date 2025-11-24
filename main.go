package main

import (
	"net/http"
	"html/template"
    "strconv"
    "strings"
    "sync"
)

// The state of the game
var (
    stateMu sync.Mutex
    state = &PageData{
        PageTitle: "Power4",
        Header: "Welcome to Medieval Power 4",
        PlayerTurn: 1,
        Caption: "Game grid",
        Grid: makeGrid(),
        LastMoveRow: -1,
        LastMoveCol: -1,
        LastMovePlayer: 0,
        Winner: 0,
        Draw: false,
    }
)

// Data of the website.
type PageData struct {
    PageTitle string
    Header  string
    PlayerTurn  int
    Caption string
    Grid    GridData
    LastMoveRow int
    LastMoveCol int
    LastMovePlayer  int
    Winner  int
    Draw    bool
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
* w : http.ResponseWriter = the page writer
* r : *http.Request = the page requester
*/
func handlerHome(w http.ResponseWriter, r *http.Request) {
    tmpl := template.Must(template.ParseFiles("power.html")) // template init from power.html
    stateMu.Lock()
    page := *state
    stateMu.Unlock()
    tmpl.Execute(w, page) // generate page
}

/*
* Generates form.
* w : http.ResponseWriter = the page writer
* r : *http.Request = the page requester
*/
func handlerForm(w http.ResponseWriter, r *http.Request) {
    tmpl := template.Must(template.ParseFiles("power.html"))
    playerTurnForm := r.FormValue("playerTurn") // gets the value in the form named "playerTurn", returns a string
    playerTurn, err := strconv.Atoi(playerTurnForm) // converts the string to an int
    if (err != nil) || ((playerTurn != 1) && (playerTurn != 2)) { // sets a default value
        playerTurn = 1
    }
    if r.Method == http.MethodPost {
        reset := r.FormValue("reset") //search for the element with name "reset"
        if reset == "true" { //if value of reset is true, if it's clicked
            stateMu.Lock()
            state.Grid = makeGrid()
            state.PlayerTurn = 1
            state.LastMoveRow = -1
            state.LastMoveCol = -1
            state.LastMovePlayer = 0
            state.Winner = 0
            state.Draw = false
            stateMu.Unlock()
            http.Redirect(w, r, r.URL.Path, http.StatusSeeOther) // returns a new GET request
            return 
        }
        colContent := r.FormValue("col")
        if colContent != "" {
            colIndex, err := strconv.Atoi(colContent)
            if err == nil {
                stateMu.Lock()
                if (state.Winner != 0) || (state.Draw) {
                    stateMu.Unlock()
                    http.Redirect(w, r, r.URL.Path, http.StatusSeeOther)
                    return 
                }
                player := state.PlayerTurn
                token := getTokenPlayer(player)
                row := insertToken(&state.Grid, colIndex, token)
                if row != -1 {
                    state.LastMoveRow = row
                    state.LastMoveCol = colIndex
                    state.LastMovePlayer = player
                    if checkWin(state) {
                        state.Winner = player
                    } else if checkDraw(state) {
                        state.Draw = true
                    } else {
                        checkPlayerTurn(state)
                    }
                }
                stateMu.Unlock()
            }
        }
        http.Redirect(w, r, r.URL.Path, http.StatusSeeOther) // returns a new GET request
        return 
    }
    stateMu.Lock()
    page := *state
    stateMu.Unlock()
    tmpl.Execute(w, page)
}

/*
* Creates an empty grid.
* return = GridData, a new grid
*/
func makeGrid() GridData {
    empty := template.HTML("")
    grid := GridData{
        Grid: []GridRow{
            {Row: []GridColumn{{empty}, {empty}, {empty}, {empty}, {empty}, {empty}, {empty}}},
            {Row: []GridColumn{{empty}, {empty}, {empty}, {empty}, {empty}, {empty}, {empty}}},
            {Row: []GridColumn{{empty}, {empty}, {empty}, {empty}, {empty}, {empty}, {empty}}},
            {Row: []GridColumn{{empty}, {empty}, {empty}, {empty}, {empty}, {empty}, {empty}}},
            {Row: []GridColumn{{empty}, {empty}, {empty}, {empty}, {empty}, {empty}, {empty}}},
            {Row: []GridColumn{{empty}, {empty}, {empty}, {empty}, {empty}, {empty}, {empty}}},
        },
    }
    return grid
}

/*
* Returns the token of a player.
* player : int = the player number
* return = a HTML template, the token of the player
*/
func getTokenPlayer(player int) template.HTML {
    if player == 1 {
        return template.HTML("⚔️")
    }
    return template.HTML("🛡️")
}

/*
* Inserts a token at given coordinates.
* grid : *GridData = the current state of the grid
* colIndex : int = the column index where to insert the token
* token : template.HTML = the token to insert
* return = an integer, the row number where the token is inserted, else -1 if the column is full
*/
func insertToken(grid *GridData, colIndex int, token template.HTML) int {
    rows := len(grid.Grid)
    cols := len(grid.Grid[0].Row)
    if (colIndex < 0) || (colIndex >= cols) {
        return -1
    }
    for row := rows - 1; row >= 0; row-- {
        if isEmpty(grid.Grid[row].Row[colIndex]) {
            grid.Grid[row].Row[colIndex].ColumnContent = token // inserts the token on the empty space
            return row
        }
    }
    return -1
}

/*
* Checks wheter a cell of a column is empty or not.
* cell : GridColumn = a column grid
* return = a boolean, true if the cell is empty, else false
*/
func isEmpty(cell GridColumn) bool {
    content := strings.TrimSpace(string(cell.ColumnContent)) // removes spaces
    return content == ""
}

/*
* Checks whose player should play.
* state : *PageData = the current state of the page
*/
func checkPlayerTurn(state *PageData) {
    if state.PlayerTurn == 1 {
        state.PlayerTurn = 2
    } else {
        state.PlayerTurn = 1
    }
}

/*
* Checks if there is a winner.
* state : *PageData = the current state of the page
* return = a boolean, true if there is a winner, else false
*/
func checkWin(state *PageData) bool {
    win := false
    rows := len(state.Grid.Grid)
    cols := len(state.Grid.Grid[0].Row)
    lastMoveRow := state.LastMoveRow
    lastMoveCol := state.LastMoveCol
    lastMovePlayer := state.LastMovePlayer
    tokenPlayer1 := "⚔️"
    tokenPlayer2 := "🛡️"
    directions := [][2]int{
        {0, 1}, // right column
        {1, 0}, // lower row
        {1, 1}, // lower right row-column
        {1, -1}, // lower left row-column
    }
    for _, direction := range directions {
        if win {
            break
        }
        directionRow := direction[0]
        directionCol := direction[1]
        count := 1 // number of aligned tokens
        rowIndex := lastMoveRow + directionRow
        colIndex := lastMoveCol + directionCol
        for {
            if rowIndex < 0 || rowIndex >= rows || colIndex < 0 || colIndex >= cols {
                break
            }
            cellContent := string(state.Grid.Grid[rowIndex].Row[colIndex].ColumnContent)
            if lastMovePlayer == 1 {
                if !strings.Contains(cellContent, tokenPlayer1) { // if there is no token of player 1
                    break
                }
            } else {
                if !strings.Contains(cellContent, tokenPlayer2) {
                    break
                }
            }
            count++ // if there is a token, raise the count
            rowIndex += directionRow
            colIndex += directionCol // going to the next token
        }
        rowIndex = lastMoveRow - directionRow
        colIndex = lastMoveCol - directionCol
        for {
            if rowIndex < 0 || rowIndex >= rows || colIndex < 0 || colIndex >= cols {
                break
            }
            cellContent := string(state.Grid.Grid[rowIndex].Row[colIndex].ColumnContent)
            if lastMovePlayer == 1 {
                if !strings.Contains(cellContent, tokenPlayer1) { // if there is no token of player 1
                    break
                }
            } else {
                if !strings.Contains(cellContent, tokenPlayer2) {
                    break
                }
            }
            count++
            rowIndex -= directionRow
            colIndex -= directionCol
        }
        if count >= 4 {
            win = true
            break
        }
    }
    return win
}

/*
* Checks if there is a draw.
* state : *PageData = the current state of the page
* return = a boolean, true if there is a draw, else false
*/
func checkDraw(state *PageData) bool {
    draw := true
    rows := len(state.Grid.Grid)
    if checkWin(state) {
        draw = false
    }
    for rowIndex := 0; rowIndex < rows; rowIndex++ {
        row := state.Grid.Grid[rowIndex].Row
        for colIndex := 0; colIndex < len(row); colIndex++ {
            cellContent := string(row[colIndex].ColumnContent)
            player1 := strings.Contains(cellContent, "⚔️")
            player2 := strings.Contains(cellContent, "🛡️")
            if !player1 && !player2 {
                draw = false
            }
        }
    }
    return draw
}