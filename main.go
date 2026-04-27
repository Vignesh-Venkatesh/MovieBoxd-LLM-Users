package main

import (
	"github.com/Vignesh-Venkatesh/MovieBoxd-LLM-Users/config"
	"github.com/Vignesh-Venkatesh/MovieBoxd-LLM-Users/logger"
)

func main() {
	_, err := config.Load()
	if err != nil {
		logger.Log(err, "error")
	}

}
