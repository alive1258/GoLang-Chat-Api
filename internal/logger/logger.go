package logger

import (
	"log"
	"os"
)

var l = log.New(os.Stdout, "[chat-api] ", log.LstdFlags|log.Lshortfile)

func Info(format string, args ...interface{})  { l.Printf("INFO  "+format, args...) }
func Error(format string, args ...interface{}) { l.Printf("ERROR "+format, args...) }
func Warn(format string, args ...interface{})  { l.Printf("WARN  "+format, args...) }