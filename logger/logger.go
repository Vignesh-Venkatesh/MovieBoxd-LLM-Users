package logger

import "log"

func Log(message any, status string) {
	switch status {
	case "success":
		log.Printf("\033[32m %v \033[0m", message)
	case "error":
		log.Printf("\033[31m %v \033[0m", message)
	case "warning":
		log.Printf("\033[33m %v \033[0m", message)
	case "info":
		log.Printf("\033[34m %v \033[0m", message)
	default:
		log.Printf("%v", message)
	}
}
