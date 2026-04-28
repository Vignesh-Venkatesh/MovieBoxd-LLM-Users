package seed

import (
	"fmt"
	"math/rand/v2"

	"github.com/Vignesh-Venkatesh/MovieBoxd-LLM-Users/actions"
	"github.com/Vignesh-Venkatesh/MovieBoxd-LLM-Users/client"
	"github.com/Vignesh-Venkatesh/MovieBoxd-LLM-Users/config"
	"github.com/Vignesh-Venkatesh/MovieBoxd-LLM-Users/llm"
	"github.com/Vignesh-Venkatesh/MovieBoxd-LLM-Users/logger"
	"github.com/Vignesh-Venkatesh/MovieBoxd-LLM-Users/movie"
)

// returns true with the given percentage chance
func roll(chance int) bool {
	return rand.IntN(100) < chance
}

func watchedBranch(c *client.Client, user config.User, m movie.Movie, cfg *config.Config) {

	var favorited bool

	// 60% chance to favorite
	if roll(60) {
		err := actions.MarkFavorited(c, user.Username, m.ID)
		if err != nil {
			logMsg := fmt.Sprintf("[ERROR] favorited failed: %v", err)
			logger.Log(logMsg, "error")
		} else {
			favorited = true
		}
	}

	// 50% chance to post a review
	if roll(50) {

		// conditionally setting rating
		var rating int
		if favorited {
			rating = rand.IntN(2) + 4 // 4 or 5
		} else {
			rating = rand.IntN(3) + 1 // 1, 2 or 3
		}

		reviewText := ""

		// 90% chance to generate review text using llm
		if roll(90) {
			logMsg := fmt.Sprintf("[INFO] generating review for %s (%d/5)...", reviewText, rating)
			logger.Log(logMsg, "info")

			generated, err := llm.GenerateReview(
				cfg.OllamaHost,
				cfg.OllamaModel,
				m.Title,
				m.Overview,
				m.ReleaseDate,
				user.Personality,
				rating,
			)

			if err != nil {
				logMsg := fmt.Sprintf("[ERROR] llm failed, posting rating only: %v", err)
				logger.Log(logMsg, "error")
			} else {
				reviewText = generated
				logMsg := fmt.Sprintf("[INFO] Review: %s", reviewText)
				logger.Log(logMsg, "info")
			}

		}

		err := actions.PostReview(c, user.Username, m.ID, rating, reviewText)
		if err != nil {
			logMsg := fmt.Sprintf("[ERROR] review failed: %v", err)
			logger.Log(logMsg, "error")
		}
	}
}

func runIteration(c *client.Client, user config.User, cfg *config.Config) {
	logMsg := fmt.Sprintf("[%s] starting iteration", user.Username)
	logger.Log(logMsg, "")

	// picking a random movie from seed_movies
	m, err := movie.FetchRandom(c, cfg.SeedMovies)
	if err != nil {
		logMsg := fmt.Sprintf("[ERROR] failed to fetch movie: %v", err)
		logger.Log(logMsg, "error")
		return
	}
	logMsg = fmt.Sprintf("[INFO] %s (%s)", m.Title, m.ReleaseDate)
	logger.Log(logMsg, "info")

	// checking what the user has already done with this movie
	status, err := actions.GetUserMovieStatus(c, user.Username, m.ID)
	if err != nil {
		logMsg := fmt.Sprintf("[ERROR] failed to get status: %v", err)
		logger.Log(logMsg, "error")
		return
	}

	// already watched - skipping
	if status.Watched {
		logger.Log("[INFO] already watched, skipping", "info")
		return
	}

	// already watchlisted
	// 50% chance to be changed to watched
	if status.Watchlisted {
		if !roll(50) {
			logger.Log("[INFO] already watchlisted, skipping", "info")
			return
		}
		logger.Log("[INFO] changed from watchlisted to watched", "info")

		err := actions.MarkWatched(c, user.Username, m.ID)
		if err != nil {
			logMsg := fmt.Sprintf("watched failed: %v", err)
			logger.Log(logMsg, "error")
			return
		}
		watchedBranch(c, user, m, cfg)
		return
	}

	// fresh movie - 50% watched branch, 50% not watched branch
	if roll(50) {
		err := actions.MarkWatched(c, user.Username, m.ID)
		if err != nil {
			logMsg := fmt.Sprintf("watched failed: %v", err)
			logger.Log(logMsg, "error")
			return
		}
		watchedBranch(c, user, m, cfg)
	} else {
		// 70% chance to watchlist, 30% no action
		if roll(70) {
			err := actions.MarkWatchlisted(c, user.Username, m.ID)
			if err != nil {
				logMsg := fmt.Sprintf("watchlist failed: %v", err)
				logger.Log(logMsg, "error")
			}
		} else {
			logger.Log("[INFO] no action taken", "info")
		}
	}

	logMsg = fmt.Sprintf("[INFO] %s done", user.Username)
	logger.Log(logMsg, "info")
}

// running loops through all users in random order each round
// each round does one iteration per user, for a total of iterations rounds
func Run(cfg *config.Config, iterations int) {
	logMsg := fmt.Sprintf("[INFO] starting seeder — %d users, %d iterations each", len(cfg.Users), iterations)
	logger.Log(logMsg, "info")

	// logging in all users upfront and storing their clients
	clients := make(map[string]*client.Client)
	for _, user := range cfg.Users {
		c := client.CreateNewClient(cfg.APIBaseURL)
		err := c.Login(user.Email, user.Password)
		if err != nil {
			logMsg := fmt.Sprintf("[ERROR] login failed for %s: %v", user.Username, err)
			logger.Log(logMsg, "error")
			continue
		}
		logMsg := fmt.Sprintf("[SUCCESS] logged in as %s", user.Username)
		logger.Log(logMsg, "success")
		clients[user.Username] = c
	}

	fmt.Println()

	// running iterations rounds, shuffling user order each round
	for i := range iterations {
		logMsg := fmt.Sprintf("[INFO] round %d/%d", i+1, iterations)
		logger.Log(logMsg, "")
		fmt.Println()

		// shuffling users for this round
		order := rand.Perm(len(cfg.Users))
		for _, idx := range order {
			user := cfg.Users[idx]
			c, ok := clients[user.Username]
			if !ok {
				continue // login failed earlier, skip
			}
			runIteration(c, user, cfg)
			fmt.Println()
		}
	}

	logger.Log("[INFO] all done!", "info")
}
