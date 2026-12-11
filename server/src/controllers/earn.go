package controllers

import (
	"context"
	"prathamguptacode/businessOnlineGame/src/config"

	"github.com/gofiber/fiber/v3"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type earnT struct {
	Count uint16 `json:"count" validate:"required,gt=0,lt=50"`
	Token string `json:"token" validate:"required"`
}

func Earn(c fiber.Ctx) error {
	earnBody := new(earnT)
	err := c.Bind().Body(earnBody)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"message": "Invalid_body"})
	}
	id, err := config.ParseJWT(earnBody.Token)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"message": "Invalid_Token"})
	}
	objectId, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"message": "Invalid_Token"})
	}
	dbRes, err := config.Database.Collection("users").UpdateOne(context.TODO(), bson.D{{"_id", objectId}}, bson.D{{"$inc", bson.D{{"balance", earnBody.Count}}}})
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "Something_went_wrong"})
	}
	if dbRes.ModifiedCount > 0 {
		return c.Status(200).JSON(fiber.Map{"message": "success"})
	}
	return c.Status(400).JSON(fiber.Map{"message": "not_modified"})
}
