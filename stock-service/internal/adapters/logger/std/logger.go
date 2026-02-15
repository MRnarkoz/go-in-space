package std

import "log"

type Logger struct{}

func New() Logger {
	return Logger{}
}

func (l Logger) Errorf(format string, args ...any) {
	log.Printf("ERROR: "+format, args...)
}
