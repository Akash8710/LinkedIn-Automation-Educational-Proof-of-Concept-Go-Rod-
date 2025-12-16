package logger

import "log"

func Init(level string) {
	log.SetPrefix("[linkedin-automation] ")
}

func Info(msg string) {
	log.Println("[INFO]", msg)
}

func Error(err error) {
	log.Println("[ERROR]", err)
}
