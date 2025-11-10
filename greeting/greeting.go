package greeting

import "fmt"

func SayHello(name string) string {
	return fmt.Sprintf("Hallo, %s! Selamat Belajar Go", name)
}

func Greet() {
	fmt.Println("Hallo, Selamat Belajar Go Modules")
}