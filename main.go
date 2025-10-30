package main

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"errors"
	"strings"
	"time"
)

type Question struct {
	Text string
	Options []string
	Answer int
}

type GameState struct {
	Name string
	Points int
	Questions []Question
	Theme string
}

func (g *GameState) ProcessCSV(filename string) {
	f, err := os.Open(filename)

	if err != nil {
		panic("erro ao ler arquivo")
	}

	defer f.Close()

	reader := csv.NewReader(f)

	records, err := reader.ReadAll()

	if err != nil {
		panic("Erro ao ler csv")
	}

	for index, record := range records {
		if index > 0 {
			correctAnswer, _ := toInt(record[5])
			question := Question{
				Text: record[0],
				Options: record[1:5],
				Answer: correctAnswer,
			}

			g.Questions = append(g.Questions, question)
		}
	}
}

func (g *GameState) Init() {
	fmt.Println("Seja bem vindo(a) ao quiz")
	fmt.Println("Escreva o seu nome:")
	reader := bufio.NewReader(os.Stdin)

	name, err := reader.ReadString('\n')

	if err != nil {
		panic("Erro ao ler a string")
	}

	g.Name = strings.TrimSpace(name)
	fmt.Printf("Vamos ao jogo %s\n", g.Name)

	fmt.Println("Escolha um tema:")
	fmt.Println("1. História")
	fmt.Println("2. Inglês")
	fmt.Println("3. Conhecimentos Gerais")
	fmt.Print("Digite o número do tema: ")

	themeChoice, err := reader.ReadString('\n')
	if err != nil {
		panic("Erro ao ler a escolha")
	}
	themeChoice = strings.TrimSpace(themeChoice)

	switch themeChoice {
	case "1":
		g.Theme = "historia.csv"
		fmt.Println("Tema selecionado: História")
	case "2":
		g.Theme = "ingles.csv"
		fmt.Println("Tema selecionado: Inglês")
	case "3":
		g.Theme = "gerais.csv"
		fmt.Println("Tema selecionado: Conhecimentos Gerais")
	default:
		panic("Tema inválido")
	}

	g.ProcessCSV(g.Theme)
}

func (g *GameState) Run() {
	const timeLimit = 10 * time.Second

	for index, question := range g.Questions {
		fmt.Printf("\033[33m %d. %s \033[0m \n", index+1, question.Text)

		for j, option := range question.Options {
			fmt.Printf("[%d] %s\n", j+1, option)
		}

		fmt.Printf("Digite uma alternativa (você tem %d segundos):\n", int(timeLimit.Seconds()))

		answerChan := make(chan int)
		errorChan := make(chan error)

		go func() {
			reader := bufio.NewReader(os.Stdin)
			read, _ := reader.ReadString('\n')
			read = strings.TrimSpace(read)
			answer, err := toInt(read)
			if err != nil {
				errorChan <- err
			} else {
				answerChan <- answer
			}
		}()

		select {
		case answer := <-answerChan:
			if answer == question.Answer {
				fmt.Println("Parabéns você acertou!!")
				g.Points += 10
			} else {
				fmt.Println("Ops! Errou!")
			}
		case err := <-errorChan:
			fmt.Println(err.Error())
			continue
		case <-time.After(timeLimit):
			fmt.Println("Tempo esgotado! Jogo encerrado.")
			return
		}
		fmt.Println("------------------------")
	}
}

func main() {
	game := &GameState{Points: 0}
	game.Init()
	game.Run()

	fmt.Printf("Fim de jogo, você fez %d pontos\n", game.Points)
}

func toInt(s string) (int, error) {
	i, err := strconv.Atoi(s)

	if err != nil {
		return 0, errors.New("não é permitido caractere diferente de número, por favor, insira um número.")
	}
	return i, nil
}
