package main

import (
	"context"
	"errors"
	"fmt"
	"github.com/dugedog/gator/internal/database"
	"github.com/google/uuid"
	"time"
)

func addfeed(s *state, cmd command) error {
	if len(cmd.Arguments) < 2 {
		return errors.New("Invalid Number of Arguments, please include the Name of the feed and the URL of the feed\n")
	}

	name := cmd.Arguments[0]
	url := cmd.Arguments[1]
	userID, err := s.db.GetUser(context.Background(), s.config.CurrentUserName)
	if err != nil {
		return fmt.Errorf("Error fetching user: %v", err)
	}
	newFeed, err := s.db.CreateFeed(context.Background(), database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      name,
		Url:       url,
		UserID:    userID,
	})
	if err != nil {
		return err
	}
	fmt.Printf("Added feed!:\n %+v\n", newFeed)
	feedID, err := s.db.Getfeed(context.Background(), newFeed.Url)
	if err != nil {

		return fmt.Errorf("Error fetchig feed id: %v\n", err)
	}
	_, err = s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{ID: uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    userID,
		FeedID:    feedID,
	})
	return nil

}
