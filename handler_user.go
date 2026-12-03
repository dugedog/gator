package main

import (
	"errors"
	"fmt"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.Arguments) == 0 {
		return errors.New("the logon handler expects a single argument, the username")
	}

	if err := s.config.SetUser(cmd.Arguments[0]); err != nil {
		return err
	}
	fmt.Printf("User %v has been set\n", cmd.Arguments[0])
	return nil
}
