package main

import (
	"fmt"
	"os"
	"ragpilot/server"
)

func main() {

	os.Setenv("GOOGLE_APPLICATION_CREDENTIALS", "D:/Code/go/RAGnition/config/credential/tama-7007-dea450999df2.json")
	fmt.Println(os.Getenv("GOOGLE_APPLICATION_CREDENTIALS"))

	server.StartServer()
}
