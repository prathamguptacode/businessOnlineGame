package controllers

import (
	"context"
	"prathamguptacode/businessOnlineGame/src/config"
	"prathamguptacode/businessOnlineGame/src/models"
	"time"

	"github.com/gofiber/fiber/v3"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type signinT struct {
	Email       string `json:"email" validate:"required,email"`
	DisplayName string `json:"displayName" validate:"required"`
}

func Signin(c fiber.Ctx) error {
	siginBody := new(signinT)
	err := c.Bind().Body(siginBody)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"message": "Invalid_Body"})
	}

	var myUser models.UserT
	err = config.Database.Collection("users").FindOne(context.TODO(), bson.D{{"email", siginBody.Email}}).Decode(&myUser)
	if err != nil {

		if err == mongo.ErrNoDocuments {
			//new user
			newUser := models.UserT{Email: siginBody.Email, DisplayName: siginBody.DisplayName, CreatedAt: time.Now(), Businesses: []models.BusinessPurchased{}, RealEstates: []models.RealEstatePurchased{}, Cars: []models.CarPurchased{}, Balance: 10000}
			dbRes, err := config.Database.Collection("users").InsertOne(context.TODO(), newUser)
			if err != nil {
				return c.Status(500).JSON(fiber.Map{"message": "Something_went_wrong"})
			}
			objectId, ok := dbRes.InsertedID.(bson.ObjectID)
			if ok == false {
				return c.Status(500).JSON(fiber.Map{"message": "Something_went_wrong"})
			}
			token, err := config.CreateJWT(objectId.Hex())
			if err != nil {
				return c.Status(500).JSON(fiber.Map{"message": "Something_went_wrong"})
			}
			return c.Status(201).JSON(fiber.Map{"user": newUser, "message": "welcome new user", "token": token})
		}

		return c.Status(500).JSON(fiber.Map{"message": "Something_went_wrong"})
	}

	//existing user
	token, err := config.CreateJWT(myUser.Id.Hex())
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "Something_went_wrong"})
	}
	return c.JSON(fiber.Map{"message": "welcome back user", "user": myUser, "token": token})
}
