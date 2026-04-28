package main

import (
	"fmt"

	"github.com/Vignesh-Venkatesh/MovieBoxd-LLM-Users/client"
	"github.com/Vignesh-Venkatesh/MovieBoxd-LLM-Users/config"
	"github.com/Vignesh-Venkatesh/MovieBoxd-LLM-Users/logger"
	"github.com/Vignesh-Venkatesh/MovieBoxd-LLM-Users/movie"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		logger.Log(err, "error")
		return
	}

	fmt.Println()

	users := cfg.Users
	demoUser := users[0]

	// logging in user and setting token
	c := client.CreateNewClient("https://movieboxd.vigneshvenkatesh.com/api")
	err = c.Login(demoUser.Email, demoUser.Password)
	if err != nil {
		logger.Log(err, "error")
		return
	}

	fmt.Println()

	// getting user stats - test
	path := fmt.Sprintf("/user/%s/stats", demoUser.Username)
	resp, _, err := c.Get(path)
	if err != nil {
		logger.Log(err, "error")
		return
	}
	fmt.Println(string(resp))

	fmt.Println()

	// posting an action
	path = fmt.Sprintf("/user/%s/movies/%d/watched", demoUser.Username, 550)
	resp, _, err = c.Post(path, "")
	if err != nil {
		logger.Log(err, "error")
		return
	}
	fmt.Println(string(resp))

	fmt.Println()

	// movie
	movie.FetchRandom(c, cfg.SeedMovies)

}
