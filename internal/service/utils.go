package service

import "log"

// logError logs error with method's prefix.
func logError(method string, err error) {
	log.Printf("[%s] error: %v", method, err)
}
