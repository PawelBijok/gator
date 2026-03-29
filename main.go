package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/PawelBijok/gator/internal/aggregator"
	c "github.com/PawelBijok/gator/internal/config"
	"github.com/PawelBijok/gator/internal/database"
	"github.com/google/uuid"

	_ "github.com/lib/pq"
)

type State struct {
	db     *database.Queries
	Config *c.Config
}

type Command struct {
	Name string
	Args []string
}

type Commands struct {
	Handlers map[string]func(*State, Command) error
}

func (c *Commands) run(s *State, cmd Command) error {
	handler, ok := c.Handlers[cmd.Name]
	if !ok {
		return fmt.Errorf("Unknown command: %s", cmd.Name)
	}
	return handler(s, cmd)
}

func (c *Commands) register(name string, f func(*State, Command) error) {
	c.Handlers[name] = f
}

func handlerLogin(s *State, cmd Command) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("Invalid number of arguments for login command")
	}
	username := cmd.Args[0]
	user, err := s.db.GetUserByName(context.Background(), username)
	if err != nil {
		return fmt.Errorf("Could not get user: %v", err)
	}
	err = c.SetUsername(user.Name)
	if err != nil {
		return fmt.Errorf("Could not set username: %v", err)
	}
	fmt.Printf("User logged in!\n")
	return nil
}
func handleRegister(s *State, cmd Command) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("Invalid number of arguments for login command")
	}
	username := cmd.Args[0]
	user, err := s.db.CreateUser(context.Background(), database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      username,
	})
	if err != nil {
		return fmt.Errorf("Could not create user: %v", err)
	}
	c.SetUsername(user.Name)
	fmt.Printf("User created and logged in! \n")
	return nil
}
func handleReset(s *State, cmd Command) error {

	err := s.db.RemoveAllUsers(context.Background())
	if err != nil {
		return fmt.Errorf("Could not reset users: %v", err)
	}
	fmt.Printf("All users removed\n")
	return nil
}

func handleList(s *State, cmd Command) error {

	users, err := s.db.GetAllUsers(context.Background())
	if err != nil {
		return fmt.Errorf("Could not get all users: %v", err)
	}
	fmt.Printf("All users:\n")

	for _, user := range users {
		if user.Name == s.Config.Username {
			fmt.Printf(" * %s (current)\n", user.Name)
		} else {
			fmt.Printf(" * %s\n", user.Name)
		}

	}
	return nil
}

func handleAggregator(s *State, cmd Command) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("You must provide duration to aggregare")
	}
	duration, err := time.ParseDuration(cmd.Args[0])
	if err != nil {
		return fmt.Errorf("Could not parse duration: %v", err)
	}
	ticker := time.NewTicker(duration)

	for ; ; <-ticker.C {
		scrapeFeed(s)
	}

	return nil
}

func handleAddFeed(s *State, cmd Command, user database.User) error {
	if len(cmd.Args) != 2 {
		return fmt.Errorf("Invalid number of arguments for add-feed command")
	}
	name := cmd.Args[0]
	url := cmd.Args[1]
	feed, err := s.db.CreateFeed(context.Background(), database.CreateFeedParams{
		ID:        uuid.New(),
		UserID:    user.ID,
		Name:      name,
		Url:       url,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	})
	if err != nil {
		return fmt.Errorf("Could not create feed: %v", err)
	}
	s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		UserID:    user.ID,
		FeedID:    feed.ID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	})
	fmt.Printf("Feed created: %s\n", feed)
	return nil
}

func handleListFeeds(s *State, cmd Command) error {
	feedsWithUsers, err := s.db.GetAllFeedsWithUsers(context.Background())
	if err != nil {
		return fmt.Errorf("Could not get feeds: %v", err)
	}
	for _, feed := range feedsWithUsers {
		fmt.Printf(" * %s (%s) created by: %s\n", feed.Name, feed.Url, feed.UserName)
	}
	return nil
}

func handlFollow(s *State, cmd Command, user database.User) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("Invalid number of arguments for follow command")
	}
	feedUrl := cmd.Args[0]
	feed, err := s.db.GetFeedByUrl(context.Background(), feedUrl)
	if err != nil {
		return fmt.Errorf("Could not get feed: %v", err)
	}
	update, err := s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		UserID:    user.ID,
		FeedID:    feed.ID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	})
	if err != nil {
		return fmt.Errorf("Could not create follow: %v", err)
	}
	fmt.Printf("Follow created for user %s: %s\n", update.UserName, update.FeedName)
	return nil
}

func handleFollowing(s *State, cmd Command, user database.User) error {
	feeds, err := s.db.GetUserFollows(context.Background(), user.ID)
	if err != nil {
		return fmt.Errorf("Could not read user follows: %s", err)
	}

	for _, feed := range feeds {
		fmt.Printf(" * %s (%s)\n", feed.Name, feed.Url)
	}
	return nil
}

func handleUnfollow(s *State, cmd Command, user database.User) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("Invalid number of arguments for unfollow command")
	}
	feedUrl := cmd.Args[0]
	feed, err := s.db.GetFeedByUrl(context.Background(), feedUrl)
	if err != nil {
		return fmt.Errorf("Could not get feed: %v", err)
	}
	err = s.db.Unfollow(context.Background(), database.UnfollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	})
	if err != nil {
		return fmt.Errorf("Could not unfollow feed")
	}
	return nil

}

func scrapeFeed(s *State) error {
	nextFeed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return fmt.Errorf("Could not get next feed to fetch: %s", err)
	}
	feed, err := aggregator.FetchFeed(context.Background(), nextFeed.Url)

	if err != nil {
		return fmt.Errorf("Could not fetch feed: %s", err)
	}

	for _, post := range feed.Channel.Item {
		var publishedAt sql.NullTime
		parsedDate, err := post.GetDate()
		if err != nil {
			publishedAt = sql.NullTime{}
		} else {
			publishedAt = sql.NullTime{Time: parsedDate}
		}

		s.db.CreatePost(context.Background(), database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
			Title:       post.Title,
			Url:         post.Link,
			Description: sql.NullString{String: post.Description},
			PublishedAt: publishedAt,
			FeedID:      nextFeed.ID,
		})
	}
	err = s.db.MarkFeedFetched(context.Background(), nextFeed.ID)
	if err != nil {
		return fmt.Errorf("Could not update feed fetched time: %s", err)
	}
	return nil
}

func handleBrowse(s *State, cmd Command, user database.User) error {
	limit := 2
	if len(cmd.Args) == 1 {
		newLimit, err := strconv.Atoi(cmd.Args[0])
		if err != nil {
			return fmt.Errorf("Limit is not a number")
		}

		limit = newLimit
	}
	posts, err := s.db.GetPostsForUser(context.Background(), database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  int32(limit),
	})
	if err != nil {
		return fmt.Errorf("Could not get posts for current user")
	}
	for _, post := range posts {
		fmt.Println(post.Title)
		fmt.Println("------------------")
		fmt.Println(post.Description.String)
		fmt.Printf("Published at: %s\n", post.PublishedAt.Time)
		fmt.Printf("Link: %s\n", post.Url)
		fmt.Println()
	}
	return nil
}

func middlewareLoggedIn(handler func(s *State, cmd Command, user database.User) error) func(*State, Command) error {
	return func(s *State, c Command) error {
		username := s.Config.Username
		if len(username) == 0 {
			return fmt.Errorf("No user logged in")
		}
		user, err := s.db.GetUserByName(context.Background(), username)
		if err != nil {
			return fmt.Errorf("Could not get user")
		}
		return handler(s, c, user)
	}
}

func main() {
	config, err := c.ReadConfig()
	if err != nil {
		fmt.Printf("Could not read config: %v\n", err)
		return
	}
	db, err := sql.Open("postgres", config.DbURL)
	dbQueries := database.New(db)
	state := State{Config: &config, db: dbQueries}
	commands := &Commands{Handlers: make(map[string]func(*State, Command) error)}
	commands.register("login", handlerLogin)
	commands.register("register", handleRegister)
	commands.register("reset", handleReset)
	commands.register("users", handleList)
	commands.register("agg", handleAggregator)
	commands.register("addfeed", middlewareLoggedIn(handleAddFeed))
	commands.register("feeds", handleListFeeds)
	commands.register("follow", middlewareLoggedIn(handlFollow))
	commands.register("following", middlewareLoggedIn(handleFollowing))
	commands.register("unfollow", middlewareLoggedIn(handleUnfollow))
	commands.register("browse", middlewareLoggedIn(handleBrowse))
	args := os.Args[1:]
	if len(args) == 0 {
		fmt.Println("No command provided")
		os.Exit(1)
	}
	err = commands.run(&state, Command{Name: args[0], Args: args[1:]})
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

}
