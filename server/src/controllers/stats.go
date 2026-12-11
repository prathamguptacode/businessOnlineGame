package controllers

import (
	"context"
	"prathamguptacode/businessOnlineGame/src/config"
	"prathamguptacode/businessOnlineGame/src/models"

	"github.com/gofiber/fiber/v3"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func Stats(c fiber.Ctx) error {
	email := c.Params("email")
	var user models.UserT
	err := config.Database.Collection("users").FindOne(context.TODO(), bson.D{{"email", email}}).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(404).JSON(fiber.Map{"message": "user not found"})
		}
		return c.Status(500).JSON(fiber.Map{"message": "Something_went_wrong"})
	}
	return c.JSON(fiber.Map{"user": user})
}

func GlobalStats(c fiber.Ctx) error {
	sortStage := bson.D{{"$sort", bson.D{{"balance", -1}}}}
	cursor, err := config.Database.Collection("users").Aggregate(context.TODO(), mongo.Pipeline{sortStage})
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "Something_went_wrong"})
	}
	var users []models.UserT
	err = cursor.All(context.TODO(), &users)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "Something_went_wrong"})
	}
	return c.JSON(fiber.Map{"users": users})
}
