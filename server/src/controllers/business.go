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

func GlobalBusiness(c fiber.Ctx) error {
	sortStage := bson.D{{"$sort", bson.D{{"investment", 1}}}}
	var business []models.BusinessT
	cursor, err := config.Database.Collection("business").Aggregate(context.TODO(), mongo.Pipeline{sortStage})
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "Something_went_wrong"})
	}
	err = cursor.All(context.TODO(), &business)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "Something_went_wrong"})
	}
	return c.JSON(fiber.Map{"business": business})
}
func GlobalEstate(c fiber.Ctx) error {
	sortStage := bson.D{{"$sort", bson.D{{"investment", 1}}}}
	var estate []models.RealEstateT
	cursor, err := config.Database.Collection("realEstate").Aggregate(context.TODO(), mongo.Pipeline{sortStage})
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "Something_went_wrong"})
	}
	err = cursor.All(context.TODO(), &estate)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "Something_went_wrong"})
	}
	return c.JSON(fiber.Map{"realEstate": estate})
}
func GlobalCar(c fiber.Ctx) error {
	sortStage := bson.D{{"$sort", bson.D{{"investment", 1}}}}
	var cars []models.CarT
	cursor, err := config.Database.Collection("car").Aggregate(context.TODO(), mongo.Pipeline{sortStage})
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "Something_went_wrong"})
	}
	err = cursor.All(context.TODO(), &cars)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "Something_went_wrong"})
	}
	return c.JSON(fiber.Map{"cars": cars})
}

type buyBusinessT struct {
	Token      string `json:"token" validate:"required"`
	BusinessId string `json:"businessId" validate:"required"`
}

func BuyBusiness(c fiber.Ctx) error {
	body := new(buyBusinessT)
	err := c.Bind().Body(body)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"message": "Invalid_body"})
	}
	id, err := config.ParseJWT(body.Token)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"message": "Invalid_Token"})
	}
	objectId, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"message": "Invalid_Token"})
	}
	businessObjectId, err := bson.ObjectIDFromHex(body.BusinessId)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"message": "Invalid_Business_Id"})
	}
	var user models.UserT
	err = config.Database.Collection("users").FindOne(context.TODO(), bson.D{{"_id", objectId}}).Decode(&user)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "Something_went_wrong"})
	}
	balance := user.Balance
	var business models.BusinessT
	err = config.Database.Collection("business").FindOne(context.TODO(), bson.D{{"_id", businessObjectId}}).Decode(&business)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "Something_went_wrong"})
	}
	if balance < business.Investment {
		return c.Status(403).JSON(fiber.Map{"message": "Insufficient_Funds"})
	}
	update := bson.D{
		{Key: "$inc", Value: bson.D{
			{Key: "balance", Value: -business.Investment},
		}},
		{Key: "$push", Value: bson.D{
			{Key: "businesses", Value: models.BusinessPurchased{BusinessId: businessObjectId, PurchaseTime: time.Now()}},
		}},
	}
	_, err = config.Database.Collection("users").UpdateOne(context.TODO(), bson.D{{"_id", objectId}}, update)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "Something_went_wrong"})
	}
	return c.JSON(fiber.Map{"message": "successfull purchase", "businessId": body.BusinessId, "newBalance": balance - business.Investment})
}

type buyCarT struct {
	Token string `json:"token" validate:"required"`
	CarId string `json:"carId" validate:"required"`
}

func BuyCar(c fiber.Ctx) error {
	body := new(buyCarT)
	err := c.Bind().Body(body)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"message": "Invalid_body"})
	}
	id, err := config.ParseJWT(body.Token)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"message": "Invalid_Token"})
	}
	objectId, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"message": "Invalid_Token"})
	}
	carObjectId, err := bson.ObjectIDFromHex(body.CarId)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"message": "Invalid_Car_Id"})
	}
	var user models.UserT
	err = config.Database.Collection("users").FindOne(context.TODO(), bson.D{{"_id", objectId}}).Decode(&user)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "Something_went_wrong"})
	}
	balance := user.Balance
	var car models.CarT
	err = config.Database.Collection("car").FindOne(context.TODO(), bson.D{{"_id", carObjectId}}).Decode(&car)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "Something_went_wrong"})
	}
	if balance < car.Investment {
		return c.Status(403).JSON(fiber.Map{"message": "Insufficient_Funds"})
	}
	update := bson.D{
		{Key: "$inc", Value: bson.D{
			{Key: "balance", Value: -car.Investment},
		}},
		{Key: "$push", Value: bson.D{
			{Key: "cars", Value: models.CarPurchased{CarId: car.Id, PurchaseTime: time.Now()}},
		}},
	}
	_, err = config.Database.Collection("users").UpdateOne(context.TODO(), bson.D{{"_id", objectId}}, update)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "Something_went_wrong"})
	}
	return c.JSON(fiber.Map{"message": "successfull purchase", "carId": body.CarId, "newBalance": balance - car.Investment})
}

type buyRealEstateT struct {
	Token        string `json:"token" validate:"required"`
	RealEstateId string `json:"realEstateId" validate:"required"`
}

func BuyEstate(c fiber.Ctx) error {
	body := new(buyRealEstateT)
	err := c.Bind().Body(body)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"message": "Invalid_body"})
	}
	id, err := config.ParseJWT(body.Token)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"message": "Invalid_Token"})
	}
	objectId, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"message": "Invalid_Token"})
	}
	estateObjectId, err := bson.ObjectIDFromHex(body.RealEstateId)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"message": "Invalid_Real_Estate_Id"})
	}
	var user models.UserT
	err = config.Database.Collection("users").FindOne(context.TODO(), bson.D{{"_id", objectId}}).Decode(&user)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "Something_went_wrong"})
	}
	balance := user.Balance
	var estate models.RealEstateT
	err = config.Database.Collection("realEstate").FindOne(context.TODO(), bson.D{{"_id", estateObjectId}}).Decode(&estate)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "Something_went_wrong"})
	}
	if balance < estate.Investment {
		return c.Status(403).JSON(fiber.Map{"message": "Insufficient_Funds"})
	}
	update := bson.D{
		{Key: "$inc", Value: bson.D{
			{Key: "balance", Value: -estate.Investment},
		}},
		{Key: "$push", Value: bson.D{
			{Key: "realEstates", Value: models.RealEstatePurchased{RealEstateId: estate.Id, PurchaseTime: time.Now()}},
		}},
	}
	_, err = config.Database.Collection("users").UpdateOne(context.TODO(), bson.D{{"_id", objectId}}, update)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "Something_went_wrong"})
	}
	return c.JSON(fiber.Map{"message": "successfull purchase", "carId": body.RealEstateId, "newBalance": balance - estate.Investment})
}
