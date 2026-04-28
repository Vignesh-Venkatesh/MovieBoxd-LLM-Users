package movie

import (
	"encoding/json"
	"fmt"
	"math/rand"

	"github.com/Vignesh-Venkatesh/MovieBoxd-LLM-Users/client"
	"github.com/Vignesh-Venkatesh/MovieBoxd-LLM-Users/config"
	"github.com/Vignesh-Venkatesh/MovieBoxd-LLM-Users/logger"
)

type Movie struct {
	ID           int    `json:"id"`
	Title        string `json:"title"`
	Overview     string `json:"overview"`
	PosterPath   string `json:"poster_path"`
	BackdropPath string `json:"backdrop_path"`
	ReleaseDate  string `json:"release_date"`
	Runtime      string `json:"runtime"`
}

type movieResponse struct {
	Msg    string `json:"msg"`
	Data   Movie  `json:"data"`
	Status int    `json:"status"`
}

// fetches a movie by tmdb id
func FetchById(c *client.Client, id int) (Movie, error) {
	path := fmt.Sprintf("/movies/%d", id)
	body, _, err := c.Get(path)
	if err != nil {
		return Movie{}, fmt.Errorf("[ERROR] failed to fetch movie %d: %w", id, err)
	}

	var res movieResponse
	err = json.Unmarshal(body, &res)
	if err != nil {
		return Movie{}, fmt.Errorf("[ERROR] failed to parse movie response: %w", err)
	}

	if res.Data.ID == 0 {
		return Movie{}, fmt.Errorf("[ERROR] empty movie returned for id %d: %s", id, res.Msg)
	}

	// logger.Log("[SUCCESS] successful: FetchById", "success")
	return res.Data, nil
}

// fetching a random movie from seed_movies and fetches its complete data
func FetchRandom(c *client.Client, seedMovies []config.SeedMovie) (Movie, error) {
	// picking random seed seed movie
	pick := seedMovies[rand.Intn(len(seedMovies))]
	logMsg := fmt.Sprintf("Fetching %s (id: %d)", pick.Title, pick.MovieId)
	logger.Log(logMsg, "info")

	return FetchById(c, pick.MovieId)
}
