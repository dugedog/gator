package main

import (
	"context"
	"fmt"
)

func handlerReset(s *state, cmd command) error {
	err := s.db.PurgeUsers(context.Background())
	if err != nil {
		return fmt.Errorf("Failed to reset database %v", err)
	}
	fmt.Println("All users have been PURGED!")
	return nil
}
