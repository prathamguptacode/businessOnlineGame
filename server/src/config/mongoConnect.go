package config

import (
	"log"
	"os"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var Database *mongo.Database

func MongoConnect() {

	dbUrl := os.Getenv("DB_URL")
	if dbUrl == "" {
		log.Fatal("DB_URL not found")
	}

	client, err := mongo.Connect(options.Client().ApplyURI(dbUrl))
	if err != nil {
		log.Fatal("Cannot connect to DB")
	}

	Database = client.Database("businessDatabase_dev")
	log.Println("Connected to DB")

}
