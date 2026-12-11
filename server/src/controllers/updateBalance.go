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

type updateBalanceT struct {
	UserId string `json:"userId" validate:"required"`
}

func UpdateBalance(c fiber.Ctx) error {
	body := new(updateBalanceT)
	err := c.Bind().Body(body)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"message": "Invalid Body"})
	}
	objectId, err := bson.ObjectIDFromHex(body.UserId)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"message": "Invalid User Id"})
	}

	var users []models.UserT

	matchFilter := bson.D{
		{"$match", bson.D{
			{"_id", objectId},
		}},
	}

	businessLookup := bson.D{
		{"$lookup", bson.D{
			{"from", "business"},
			{"localField", "businesses.businessId"},
			{"foreignField", "_id"},
			{"as", "businessDocs"},
		}},
	}
	businessSet := bson.D{
		{"$set", bson.D{
			{"businesses", bson.D{
				{"$map", bson.D{
					{"input", "$businesses"},
					{"as", "item"},
					{"in", bson.D{
						{"$mergeObjects", bson.A{
							"$$item",
							bson.D{
								{"business", bson.D{
									{"$arrayElemAt", bson.A{
										bson.D{
											{"$filter", bson.D{
												{"input", "$businessDocs"},
												{"as", "doc"},
												{"cond", bson.D{
													{"$eq", bson.A{
														"$$doc._id",
														"$$item.businessId",
													}},
												}},
											}},
										},
										0,
									}},
								}},
							},
						}},
					}},
				}},
			}},
		}},
	}

	realEstateLookup := bson.D{
		{"$lookup", bson.D{
			{"from", "realEstate"},
			{"localField", "realEstates.realEstateId"},
			{"foreignField", "_id"},
			{"as", "realEstateDocs"},
		}},
	}
	realEstateSet := bson.D{
		{"$set", bson.D{
			{"realEstates", bson.D{
				{"$map", bson.D{
					{"input", "$realEstates"},
					{"as", "item"},
					{"in", bson.D{
						{"$mergeObjects", bson.A{
							"$$item",
							bson.D{
								{"realEstate", bson.D{
									{"$arrayElemAt", bson.A{
										bson.D{
											{"$filter", bson.D{
												{"input", "$realEstateDocs"},
												{"as", "doc"},
												{"cond", bson.D{
													{"$eq", bson.A{
														"$$doc._id",
														"$$item.realEstateId",
													}},
												}},
											}},
										},
										0,
									}},
								}},
							},
						}},
					}},
				}},
			}},
		}},
	}

	carLookup := bson.D{
		{"$lookup", bson.D{
			{"from", "car"},
			{"localField", "cars.carId"},
			{"foreignField", "_id"},
			{"as", "carDocs"},
		}},
	}
	carSet := bson.D{
		{"$set", bson.D{
			{"cars", bson.D{
				{"$map", bson.D{
					{"input", "$cars"},
					{"as", "item"},
					{"in", bson.D{
						{"$mergeObjects", bson.A{
							"$$item",
							bson.D{
								{"car", bson.D{
									{"$arrayElemAt", bson.A{
										bson.D{
											{"$filter", bson.D{
												{"input", "$carDocs"},
												{"as", "doc"},
												{"cond", bson.D{
													{"$eq", bson.A{
														"$$doc._id",
														"$$item.carId",
													}},
												}},
											}},
										},
										0,
									}},
								}},
							},
						}},
					}},
				}},
			}},
		}},
	}

	unsetTemporaryFields := bson.D{
		{"$unset", bson.A{
			"businessDocs",
			"realEstateDocs",
			"carDocs",
		}},
	}

	cursor, err := config.Database.Collection("users").Aggregate(context.TODO(), mongo.Pipeline{
		matchFilter,
		businessLookup,
		businessSet,
		realEstateLookup,
		realEstateSet,
		carLookup,
		carSet,
		unsetTemporaryFields,
	})
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "Something went wrong"})
	}
	err = cursor.All(context.TODO(), &users)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "Something went wrong"})
	}
	if len(users) < 1 {
		return c.Status(404).JSON(fiber.Map{"message": "User not found"})
	}
	user := users[0]

	incrementBalance := 0.0
	//
	for _, business := range user.Businesses {
		returnAmount := business.Business.ReturnAmount
		returnTime := business.Business.ReturnTime
		purchaseTime := business.PurchaseTime
		currentTime := time.Now()
		timePassed := currentTime.Sub(purchaseTime)
		amt := 0.0
		var newPurchaseTime time.Time
		if returnTime == "15m" {
			multiplier := int(timePassed.Minutes()) / 15
			amt = float64(multiplier) * returnAmount
			newPurchaseTime = purchaseTime.Add(
				time.Duration(multiplier) * 15 * time.Minute,
			)
		} else if returnTime == "30m" {
			multiplier := int(timePassed.Minutes()) / 30
			amt = float64(multiplier) * returnAmount
			newPurchaseTime = purchaseTime.Add(
				time.Duration(multiplier) * 30 * time.Minute,
			)
		} else if returnTime == "1h" {
			multiplier := int(timePassed.Hours())
			amt = float64(multiplier) * returnAmount
			newPurchaseTime = purchaseTime.Add(
				time.Duration(multiplier) * 1 * time.Hour,
			)
		} else if returnTime == "3h" {
			multiplier := int(timePassed.Hours()) / 3
			amt = float64(multiplier) * returnAmount
			newPurchaseTime = purchaseTime.Add(
				time.Duration(multiplier) * 3 * time.Hour,
			)
		} else if returnTime == "12h" {
			multiplier := int(timePassed.Hours()) / 12
			amt = float64(multiplier) * returnAmount
			newPurchaseTime = purchaseTime.Add(
				time.Duration(multiplier) * 12 * time.Hour,
			)
		} else if returnTime == "24hr" {
			multiplier := int(timePassed.Hours()) / 24
			amt = float64(multiplier) * returnAmount
			newPurchaseTime = purchaseTime.Add(
				time.Duration(multiplier) * 24 * time.Hour,
			)
		} else {
			//return time == 48h
			multiplier := int(timePassed.Hours()) / 48
			amt = float64(multiplier) * returnAmount
			newPurchaseTime = purchaseTime.Add(
				time.Duration(multiplier) * 48 * time.Hour,
			)
		}
		if amt > 0.0 {
			//means there is inc
			//update by 3 finds the purchaseTime
			filter := bson.D{
				{"_id", objectId},
				{"businesses.businessId", business.BusinessId},
				{"businesses.purchaseTime", purchaseTime},
			}
			update := bson.D{
				{"$set", bson.D{
					{"businesses.$.purchaseTime", newPurchaseTime},
				}},
			}
			_, err := config.Database.Collection("users").UpdateOne(context.TODO(), filter, update)
			if err != nil {
				return c.Status(500).JSON(fiber.Map{"message": "Something went wrong"})
			}
		}
		incrementBalance += amt
	}
	for _, car := range user.Cars {
		returnAmount := car.Car.ReturnAmount
		returnTime := car.Car.ReturnTime
		purchaseTime := car.PurchaseTime
		currentTime := time.Now()
		timePassed := currentTime.Sub(purchaseTime)
		amt := 0.0
		var newPurchaseTime time.Time
		if returnTime == "15m" {
			multiplier := int(timePassed.Minutes()) / 15
			amt = float64(multiplier) * returnAmount
			newPurchaseTime = purchaseTime.Add(
				time.Duration(multiplier) * 15 * time.Minute,
			)
		} else if returnTime == "30m" {
			multiplier := int(timePassed.Minutes()) / 30
			amt = float64(multiplier) * returnAmount
			newPurchaseTime = purchaseTime.Add(
				time.Duration(multiplier) * 30 * time.Minute,
			)
		} else if returnTime == "1h" {
			multiplier := int(timePassed.Hours())
			amt = float64(multiplier) * returnAmount
			newPurchaseTime = purchaseTime.Add(
				time.Duration(multiplier) * 1 * time.Hour,
			)
		} else if returnTime == "3h" {
			multiplier := int(timePassed.Hours()) / 3
			amt = float64(multiplier) * returnAmount
			newPurchaseTime = purchaseTime.Add(
				time.Duration(multiplier) * 3 * time.Hour,
			)
		} else if returnTime == "12h" {
			multiplier := int(timePassed.Hours()) / 12
			amt = float64(multiplier) * returnAmount
			newPurchaseTime = purchaseTime.Add(
				time.Duration(multiplier) * 12 * time.Hour,
			)
		} else if returnTime == "24hr" {
			multiplier := int(timePassed.Hours()) / 24
			amt = float64(multiplier) * returnAmount
			newPurchaseTime = purchaseTime.Add(
				time.Duration(multiplier) * 24 * time.Hour,
			)
		} else {
			//return time == 48h
			multiplier := int(timePassed.Hours()) / 48
			amt = float64(multiplier) * returnAmount
			newPurchaseTime = purchaseTime.Add(
				time.Duration(multiplier) * 48 * time.Hour,
			)
		}
		if amt > 0.0 {
			//means there is inc
			//update by 3 finds the purchaseTime
			filter := bson.D{
				{"_id", objectId},
				{"cars.carId", car.CarId},
				{"cars.purchaseTime", purchaseTime},
			}
			update := bson.D{
				{"$set", bson.D{
					{"cars.$.purchaseTime", newPurchaseTime},
				}},
			}
			_, err := config.Database.Collection("users").UpdateOne(context.TODO(), filter, update)
			if err != nil {
				return c.Status(500).JSON(fiber.Map{"message": "Something went wrong"})
			}
		}
		incrementBalance += amt
	}
	for _, estate := range user.RealEstates {
		returnAmount := estate.RealEstate.ReturnAmount
		returnTime := estate.RealEstate.ReturnTime
		purchaseTime := estate.PurchaseTime
		currentTime := time.Now()
		timePassed := currentTime.Sub(purchaseTime)
		amt := 0.0
		var newPurchaseTime time.Time
		if returnTime == "15m" {
			multiplier := int(timePassed.Minutes()) / 15
			amt = float64(multiplier) * returnAmount
			newPurchaseTime = purchaseTime.Add(
				time.Duration(multiplier) * 15 * time.Minute,
			)
		} else if returnTime == "30m" {
			multiplier := int(timePassed.Minutes()) / 30
			amt = float64(multiplier) * returnAmount
			newPurchaseTime = purchaseTime.Add(
				time.Duration(multiplier) * 30 * time.Minute,
			)
		} else if returnTime == "1h" {
			multiplier := int(timePassed.Hours())
			amt = float64(multiplier) * returnAmount
			newPurchaseTime = purchaseTime.Add(
				time.Duration(multiplier) * 1 * time.Hour,
			)
		} else if returnTime == "3h" {
			multiplier := int(timePassed.Hours()) / 3
			amt = float64(multiplier) * returnAmount
			newPurchaseTime = purchaseTime.Add(
				time.Duration(multiplier) * 3 * time.Hour,
			)
		} else if returnTime == "12h" {
			multiplier := int(timePassed.Hours()) / 12
			amt = float64(multiplier) * returnAmount
			newPurchaseTime = purchaseTime.Add(
				time.Duration(multiplier) * 12 * time.Hour,
			)
		} else if returnTime == "24hr" {
			multiplier := int(timePassed.Hours()) / 24
			amt = float64(multiplier) * returnAmount
			newPurchaseTime = purchaseTime.Add(
				time.Duration(multiplier) * 24 * time.Hour,
			)
		} else {
			//return time == 48h
			multiplier := int(timePassed.Hours()) / 48
			amt = float64(multiplier) * returnAmount
			newPurchaseTime = purchaseTime.Add(
				time.Duration(multiplier) * 48 * time.Hour,
			)
		}
		if amt > 0.0 {
			//means there is inc
			//update by 3 finds the purchaseTime
			filter := bson.D{
				{"_id", objectId},
				{"realEstates.realEstateId", estate.RealEstateId},
				{"realEstates.purchaseTime", purchaseTime},
			}
			update := bson.D{
				{"$set", bson.D{
					{"realEstates.$.purchaseTime", newPurchaseTime},
				}},
			}
			_, err := config.Database.Collection("users").UpdateOne(context.TODO(), filter, update)
			if err != nil {
				return c.Status(500).JSON(fiber.Map{"message": "Something went wrong"})
			}
		}
		incrementBalance += amt
	}

	_, err = config.Database.Collection("users").UpdateOne(context.TODO(), bson.D{{"_id", objectId}}, bson.D{{"$inc", bson.D{{"balance", incrementBalance}}}})
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "Something went wrong"})
	}
	return c.JSON(fiber.Map{"message": "updatedBalance", "newBalance": user.Balance + incrementBalance})

}
