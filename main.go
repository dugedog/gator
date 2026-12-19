package main

import (
	"database/sql"
	"github.com/dugedog/gator/internal/config"
	"github.com/dugedog/gator/internal/database"
	_ "github.com/lib/pq"
	"log"
	"os"
)

type state struct {
	config *config.Config
	db     *database.Queries
}

func main() {
	cfg, err := config.Read()
	if err != nil {
	}
	db, err := sql.Open("postgres", cfg.DB_URL)
	if err != nil {
		log.Fatalf("error loading databse: %v\n", err)
	}

	programState := &state{
		config: &cfg,
		db:     database.New(db),
	}

	programCommands := commands{
		list: make(map[string]func(*state, command) error),
	}

	programCommands.register("login", handlerLogin)
	programCommands.register("register", hanlderRegister)
	programCommands.register("reset", handlerReset)
	programCommands.register("users", handlerGetUsers)
	programCommands.register("agg", handlerAgg)
	programCommands.register("addfeed", addfeed)
	programCommands.register("feeds", feeds)
	programCommands.register("follow", handlerFollow)
	programCommands.register("following", handlerFollowing)

	if len(os.Args) < 2 {
		log.Fatalln("Error: At least one argument required")
	}
	userCommand := command{
		Name:      os.Args[1],
		Arguments: os.Args[2:],
	}

	err = programCommands.run(programState, userCommand)

	if err != nil {
		log.Fatalf("Error: %v", err)
	}

}
