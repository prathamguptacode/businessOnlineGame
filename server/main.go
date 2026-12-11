package main

import (
	"log"
	"prathamguptacode/businessOnlineGame/src"

	"github.com/joho/godotenv"
)

func main() {

	godotenv.Load()
	log.Println("Hello GO!!!! after long time")
	src.Server()

}
