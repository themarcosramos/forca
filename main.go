package main

import (
	"fmt"
	"math/rand"
	"net/http"
	"strings"
	"time"

	"github.com/labstack/echo/v4"
)

type GameState struct {
	words      []string
	chosenWord string
	showWord   string
}

type Request struct {
	Letter string `json:"letter"`
}

var gameState GameState

func getWord(c echo.Context) error {
	wrd := fmt.Sprintf("word: %s", gameState.showWord)
	return c.String(http.StatusOK, wrd)
}

func insertWord(c echo.Context) error {
	var req Request
	if err := c.Bind(&req); err != nil {
		return c.String(http.StatusBadRequest, "Bad request")
	}
	processLetter(req.Letter)
	word := fmt.Sprintf("word: %s", gameState.showWord)
	return c.String(http.StatusOK, word)
}
func newGame(c echo.Context) error {
	gameState.showWord = ""
	initGame()
	wrd := fmt.Sprintf("word: %s", gameState.showWord)
	return c.String(http.StatusOK, wrd)
}

func main() {
	initGame()

	//inicia servidor
	e := echo.New()
	e.GET("/word", getWord)
	e.GET("/word/new", newGame)
	e.POST("/word", insertWord)
	e.Logger.Fatal(e.Start(":1323"))
}

func initGame() {
	gameState.words = []string{"peteca", "luz", "janela", "abacaxi", "suquinho"}

	//gera indice aleatório
	reader := rand.New(rand.NewSource(time.Now().UnixNano()))
	index := reader.Intn(len(gameState.words))

	gameState.chosenWord = gameState.words[index]

	for range gameState.chosenWord {
		gameState.showWord += "_"
	}
}

func processLetter(letter string) {
	letter = strings.ToLower(strings.TrimSpace(letter))
	if letter == "" {
		return
	}

	// se enviaram a palavra inteira como tentativa
	if len([]rune(letter)) > 1 {
		if letter == gameState.chosenWord {
			gameState.showWord = gameState.chosenWord
		}
	} else {
		if strings.Contains(gameState.chosenWord, letter) {
			for i, c := range gameState.chosenWord {
				if string(c) == letter {
					gameState.showWord = gameState.showWord[:i] + letter + gameState.showWord[i+1:]
				}
			}
		}
	}

	// verificar vitória com base em showWord (sem underscores)
	if !strings.Contains(gameState.showWord, "_") {
		txt := "Parabéns! Você ganhou! \n"
		gameState.showWord = txt
	}
}
