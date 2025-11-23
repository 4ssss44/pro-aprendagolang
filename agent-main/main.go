package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"

	"github.com/aprendagolang/agent/agenda"
	"github.com/aprendagolang/agent/brain"
	"github.com/aprendagolang/agent/database"
)

func main() {
	db := database.InitDatabase()
	defer db.Close()

	tools := database.GetTools()
	tools = append(tools, agenda.GetTools()...)

	agent, err := brain.NewAgent(context.Background(), db, tools...)
	if err != nil {
		log.Fatal(err)
	}
	agent.Debug = true

	if agent.Debug {
		fmt.Println("Debug mode enabled")
	}

	fmt.Println("Assistente: Seja bem vindo ao consultório virtual! Em que posso ajudar?")

	ctx := context.Background()
	for {
		reader := bufio.NewReader(os.Stdin)
		fmt.Print("Eu: ")
		input, _ := reader.ReadString('\n')

		resp, err := agent.SendMessage(ctx, input)
		if err != nil {
			log.Fatal(err)
		}

		fmt.Printf("Assistente: %s\n", resp.Text())
	}
}
