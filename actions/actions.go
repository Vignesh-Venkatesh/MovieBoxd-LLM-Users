package actions

import (
	"encoding/json"
	"fmt"

	"github.com/Vignesh-Venkatesh/MovieBoxd-LLM-Users/client"
	"github.com/Vignesh-Venkatesh/MovieBoxd-LLM-Users/logger"
)

type actionResponse struct {
	Msg    string `json:"msg"`
	Status int    `json:"status"`
}

type movieStatus struct {
	Watched     bool `json:"watched"`
	Favorited   bool `json:"favorited"`
	Watchlisted bool `json:"watchlisted"`
	Review      any  `json:"review"`
}

type statusResponse struct {
	Msg    string      `json:"msg"`
	Status int         `json:"status"`
	Data   movieStatus `json:"data"`
}

type reviewPayload struct {
	Rating int    `json:"rating"`
	Review string `json:"review"`
}

func parse(body []byte) (actionResponse, error) {
	var res actionResponse
	err := json.Unmarshal(body, &res)
	if err != nil {
		return actionResponse{}, fmt.Errorf("[ERROR] failed to parse response: %w", err)
	}
	return res, nil
}

// checking what hte user has already done with the movie
func GetUserMovieStatus(c *client.Client, username string, movieID int) (movieStatus, error) {

	// making GET request
	path := fmt.Sprintf("/user/%s/movies/%d/status", username, movieID)
	body, _, err := c.Get(path)
	if err != nil {
		return movieStatus{}, fmt.Errorf("[ERROR] failed to get movie status: %w", err)
	}

	// response
	var res statusResponse
	err = json.Unmarshal(body, &res)
	if err != nil {
		return movieStatus{}, fmt.Errorf("[ERROR] failed to parse status response: %w", err)
	}

	logger.Log("[SUCCESS] fetched user movie status", "success")
	return res.Data, nil
}

// marks a movie as watched for the user
func MarkWatched(c *client.Client, username string, movieID int) error {

	// making request
	path := fmt.Sprintf("/user/%s/movies/%d/watched", username, movieID)
	body, _, err := c.Post(path, nil)
	if err != nil {
		return fmt.Errorf("[ERROR] watched action failed: %w", err)
	}

	// response
	resp, err := parse(body)
	if err != nil {
		return err
	}

	logMsg := fmt.Sprintf("[WATCHED] %s\n", resp.Msg)
	logger.Log(logMsg, "info")
	return nil
}

// marks a movie as favorited for the user
func MarkFavorited(c *client.Client, username string, movieID int) error {

	// making request
	path := fmt.Sprintf("/user/%s/movies/%d/favorited", username, movieID)
	body, _, err := c.Post(path, nil)
	if err != nil {
		return fmt.Errorf("[ERROR] favorited action failed: %w", err)
	}

	// response
	resp, err := parse(body)
	if err != nil {
		return err
	}

	logMsg := fmt.Sprintf("[FAVORITED] %s\n", resp.Msg)
	logger.Log(logMsg, "info")
	return nil
}

// marks a movie as watchlisted for the user
func MarkWatchlisted(c *client.Client, username string, movieID int) error {

	// making request
	path := fmt.Sprintf("/user/%s/movies/%d/watchlisted", username, movieID)
	body, _, err := c.Post(path, nil)
	if err != nil {
		return fmt.Errorf("[ERROR] watchlisted action failed: %w", err)
	}

	// response
	resp, err := parse(body)
	if err != nil {
		return err
	}

	logMsg := fmt.Sprintf("[WATCHLISTED] %s\n", resp.Msg)
	logger.Log(logMsg, "info")
	return nil
}

// posting a rating and optional review text for a movie
func PostReview(c *client.Client, username string, movieID int, rating int, review string) error {

	// making request
	path := fmt.Sprintf("/user/%s/movies/%d/review", username, movieID)
	body, _, err := c.Post(path, reviewPayload{Rating: rating, Review: review})
	if err != nil {
		return fmt.Errorf("[ERROR] review action failed: %w", err)
	}

	// response
	resp, err := parse(body)
	if err != nil {
		return err
	}

	logMsg := fmt.Sprintf("[REVIEWED] %s\n", resp.Msg)
	logger.Log(logMsg, "info")
	return nil
}
