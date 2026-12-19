package main

import (
	"context"
	"fmt"
	"time"

	"github.com/dugedog/gator/internal/database"
	"github.com/google/uuid"
)

func handlerFollow(s *state, cmd command) error {
	if len(cmd.Arguments) == 0 {
		return fmt.Errorf("Please include the URL of the feed")
	}
	url := cmd.Arguments[0]
	userID, err := s.db.GetUser(context.Background(), s.config.CurrentUserName)
	if err != nil {
		return fmt.Errorf("Error fetching user id: %v", err)
	}
	feedID, err := s.db.Getfeed(context.Background(), url)
	if err != nil {
		return fmt.Errorf("Error fetching URL: %v\n", err)

	}

	feedfollow, err := s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    userID,
		FeedID:    feedID,
	})
	if err != nil {
		return fmt.Errorf("Error creating follow feed: %v", err)
	}
	fmt.Printf("Name: %v\n", feedfollow.UserName)
	fmt.Printf("Feed: %v\n", feedfollow.FeedName)
	return nil
}
