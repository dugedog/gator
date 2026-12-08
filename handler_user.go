package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/dugedog/gator/internal/database"
	"github.com/google/uuid"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.Arguments) == 0 {
		return errors.New("the logon handler expects a single argument, the username")
	}
	name := cmd.Arguments[0]

	_, err := s.db.GetUser(context.Background(), sql.NullString{
		String: name,
		Valid:  true})
	if err != nil {
		return fmt.Errorf("error finding user: %v. %v", name, err)
	}

	err = s.config.SetUser(name)

	if err != nil {
		return fmt.Errorf("usage: %s <name>", cmd.Name)

	}

	fmt.Printf("User %v has been set\n", name)

	return nil
}

func hanlderRegister(s *state, cmd command) error {
	if len(cmd.Arguments) != 1 {
		return errors.New("Please include a username")
	}
	name := cmd.Arguments[0]
	userParams := database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name: sql.NullString{
			String: name,
			Valid:  true,
		},
	}

	databaseUser, err := s.db.CreateUser(context.Background(), userParams)
	if err != nil {
		return fmt.Errorf("Failed to create user: %v", err)
	}

	err = s.config.SetUser(name)
	if err != nil {
		return fmt.Errorf("Failed to set user in config file: %", err)
	}

	fmt.Println(databaseUser)
	return nil
}
