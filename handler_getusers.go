package main

import (
	"context"
	"fmt"
)

func handlerGetUsers(s *state, cmd command) error {
	allUsers, err := s.db.GetUsers(context.Background())
	if err != nil {
		return fmt.Errorf("Error fetching users: %v", err)
	}

	for _, user := range allUsers {
		if user == s.config.CurrentUserName {
			fmt.Printf("* %v (current)\n", user)
		} else {
			fmt.Printf("* %v\n", user)
		}
	}

	return nil
}
