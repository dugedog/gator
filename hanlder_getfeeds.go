package main

import (
	"context"
	"fmt"
)

func feeds(s *state, cmd command) error {
	feedList, err := s.db.Getfeeds(context.Background())
	if err != nil {
		return err
	}
	fmt.Print("***** Feeds *****\n\n")
	for _, feed := range feedList {
		fmt.Printf("Feed: %v\nURL:  %v\nUser: %v\n\n", feed.FeedName, feed.Url, feed.UserName.String)
	}
	return nil
}
