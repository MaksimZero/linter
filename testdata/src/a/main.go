package main

import "log"

func main() {
    log.Println("server started") // OK
    log.Println("Server started") // want "log message should start with a lowercase letter \"Server started\""

    log.Println("hello world") // OK
    log.Println("привет мир") // want "log message contains not English character 'п'"

    log.Println("all good") // OK
    log.Println("all good!") // want "log message contains special character or emoji: '!'"

    log.Println("user authenticated") // OK
    log.Println("password 123") // want "log message may contain sensitive data: found \"password\": \"password 123\""
}