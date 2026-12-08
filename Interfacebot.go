package main

import (
	"fmt"
)

type bot interface {
	getGreeting() string
}

type englishBot struct{}
type spanishBot struct{}
type hindiBot struct{}
type filipinBot struct{}

func main() {
	eb := englishBot{}
	sb := spanishBot{}
	hi := hindiBot{}
	fi := filipinBot{}

	printGreeting(eb)
	printGreeting(sb)
	printGreeting(hi)
	printGreeting(fi)
}

func printGreeting(b bot) {
	fmt.Println(b.getGreeting())
}

// func printGreeting(sb spanishBot) {
// 	println(sb.getGreeting())
//}

func (englishBot) getGreeting() string {
	return "Hello!"
}
func (spanishBot) getGreeting() string {
	return "Hola!"
}

func (hindiBot) getGreeting() string {
	return "Namaste!"
}

func (filipinBot) getGreeting() string {
	return "Kumusta!"
}
