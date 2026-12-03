package main

import "errors"

type command struct {
	Name      string
	Arguments []string
}

type commands struct {
	list map[string]func(*state, command) error
}

func (c *commands) run(s *state, cmd command) error {

	commandToExecute, OK := c.list[cmd.Name]
	if !OK {
		return errors.New("Error: No such command")
	}

	if err := commandToExecute(s, cmd); err != nil {
		return err
	}

	return nil
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.list[name] = f
}
