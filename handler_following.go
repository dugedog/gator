package main

import (
	"context"
	"fmt"
)

func handlerFollowing(s *state, cfg command) error {
	userID, err := s.db.GetUser(context.Background(), s.config.CurrentUserName)
	if err != nil {
		fmt.Errorf("Error fetching user id: %v", err)
	}
	feedList, err := s.db.GetFeedFollowsForUser(context.Background(), userID)

	fmt.Printf("%v's is following %v feeds:\n", s.config.CurrentUserName, len(feedList))
	for i, feed := range feedList {
		fmt.Printf("%v. %v\n", i+1, feed.Feedname)

	}
	return nil
}
