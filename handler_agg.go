package main

import (
	"context"
	"fmt"
	"html"
)

func handlerAgg(s *state, cmd command) error {

	value, err := fetchFeed(context.Background(), "https://www.wagslane.dev/index.xml")
	if err != nil {
		return err

	}
	for _, item := range value.Channel.Item {
		fmt.Println(html.UnescapeString(item.Title))
		fmt.Println(html.UnescapeString(item.Description))
	}

	return nil

}
