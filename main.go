package main

import (
	"github.com/dugedog/gator/internal/config"
	"log"
	"os"
)

type state struct {
	config *config.Config
}

func main() {
	cfg, err := config.Read()
	if err != nil {
		log.Fatalf("error reading config: %v\n", err)
	}

	var programState state
	programState.config = &cfg

	programCommands := commands{
		list: make(map[string]func(*state, command) error),
	}

	programCommands.register("login", handlerLogin)

	if len(os.Args) < 2 {
		log.Fatalln("Error: At least one argument required")
	}
	userCommand := command{
		Name:      os.Args[1],
		Arguments: os.Args[2:],
	}

	err = programCommands.run(&programState, userCommand)

	if err != nil {
		log.Fatalf("Error: %v", err)
	}

}
