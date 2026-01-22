package main

import (
	"context"
	"fmt"
	"gator/internal/database"
	"time"

	"github.com/google/uuid"
)

func handlerAddFeed(s *state, cmd command) error {
	user, err := s.db.GetUser(context.Background(), s.cfg.CurrentUsername)
	if err != nil {
		return fmt.Errorf("could not get current user: %v", err)
	}
	if len(cmd.Args) != 2 {
		return fmt.Errorf("usage: %v <name> <url>", cmd.Name)
	}
	name := cmd.Args[0]
	url := cmd.Args[1]
	feed, err := s.db.CreateFeed(context.Background(), database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		Name:      name,
		Url:       url,
		UserID:    user.ID,
	})
	if err != nil {
		return fmt.Errorf("could not create feed: %v", err)
	}
	_, err = s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		UserID:    user.ID,
		FeedID:    feed.ID,
	})
	if err != nil {
		return fmt.Errorf("could not create feed follow: %v", err)
	}
	fmt.Println("Feed created successfully:")
	printFeed(feed)
	return nil
}

func printFeed(feed database.Feed) {
	fmt.Println("=========================")
	fmt.Printf("ID: %s\n", feed.ID)
	fmt.Printf("Created At: %s\n", feed.CreatedAt)
	fmt.Printf("Updated At: %s\n", feed.UpdatedAt)
	fmt.Printf("Name: %s\n", feed.Name)
	fmt.Printf("URL: %s\n", feed.Url)
	fmt.Printf("UserID: %s\n", feed.UserID)
	fmt.Println()
}

func printFeedWithName(feeds []database.GetFeedsWithUserNamesRow) {
	for _, feed := range feeds {
		fmt.Println("=========================")
		fmt.Printf("Name: %s\n", feed.Name)
		fmt.Printf("URL: %s\n", feed.Url)
		fmt.Printf("Created by: %s\n", feed.UserName)
		fmt.Println()
	}
}

func handlerFeeds(s *state, cmd command) error {
	rssFeeds, err := s.db.GetFeedsWithUserNames(context.Background())
	if err != nil {
		return fmt.Errorf("could not get feeds: %v", err)
	}
	err = printAllFeeds(rssFeeds)
	if err != nil {
		return err
	}
	return nil
}

func printAllFeeds(feeds []database.GetFeedsWithUserNamesRow) error {
	if len(feeds) == 0 {
		return fmt.Errorf("must be multiple feeds to print all feeds")
	}
	printFeedWithName(feeds)
	return nil
}

func handlerFollowFeed(s *state, cmd command) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("usage: %v <feed_url>", cmd.Name)
	}
	userToFollow, err := s.db.GetUser(context.Background(), s.cfg.CurrentUsername)
	if err != nil {
		return fmt.Errorf("could not get current user: %v", err)
	}
	urlToFollow := cmd.Args[0]
	feedToFollow, err := s.db.GetFeedByURL(context.Background(), urlToFollow)
	if err != nil {
		return fmt.Errorf("could not get feed by URL: %v", err)
	}
	follow, err := s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		UserID:    userToFollow.ID,
		FeedID:    feedToFollow.ID,
	})
	if err != nil {
		return fmt.Errorf("could not create feed follow: %v", err)
	}
	printFollowFeed(follow)
	return nil
}

func printFollowFeed(followFeed database.CreateFeedFollowRow) {
	fmt.Println("=========================")
	fmt.Printf("Feed Name: %v\n", followFeed.FeedName)
	fmt.Printf("User Name: %v\n", followFeed.UserName)
	fmt.Println()
}

func printFollowedFeeds(feeds []database.GetFeedFollowsForUserRow) {
	for _, feed := range feeds {
		fmt.Println("=========================")
		fmt.Printf("Feed Name: %v\n", feed.FeedName)
		fmt.Printf("User Name: %v\n", feed.UserName)
		fmt.Println()
	}
}

func handlerGetFeedsForUser(s *state, cmd command) error {
	currentUser, err := s.db.GetUser(context.Background(), s.cfg.CurrentUsername)
	if err != nil {
		return fmt.Errorf("could not get current user: %v", err)
	}
	follows, err := s.db.GetFeedFollowsForUser(context.Background(), currentUser.ID)
	if err != nil {
		return fmt.Errorf("could not get feed follows: %v", err)
	}
	printFollowedFeeds(follows)
	return nil
}
