package main

import (
	"fmt"
	"golang-modules/greeting"
)

func main() {
	message := greeting.SayHello("apip")
	fmt.Println(message)

	greeting.SayHello("apip")
}