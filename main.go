package main

import (
	"github.com/Vignesh-Venkatesh/MovieBoxd-LLM-Users/config"
	"github.com/Vignesh-Venkatesh/MovieBoxd-LLM-Users/logger"
	"github.com/Vignesh-Venkatesh/MovieBoxd-LLM-Users/seed"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		logger.Log(err, "error")
		return
	}

	seed.Run(cfg, 100)

}
