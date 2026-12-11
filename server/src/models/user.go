package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type UserT struct {
	Id          bson.ObjectID         `json:"_id,omitempty" bson:"_id,omitempty"`
	Email       string                `json:"email" bson:"email" validate:"required"`
	DisplayName string                `json:"displayName" bson:"displayName"`
	Balance     float64               `json:"balance" bson:"balance"`
	CreatedAt   time.Time             `json:"createdAt" bson:"createdAt" validate:"required"`
	Businesses  []BusinessPurchased   `json:"businesses" bson:"businesses"`
	RealEstates []RealEstatePurchased `json:"realEstates" bson:"realEstates"`
	Cars        []CarPurchased        `json:"cars" bson:"cars"`
}

type BusinessPurchased struct {
	BusinessId   bson.ObjectID `json:"businessId" bson:"businessId"`
	PurchaseTime time.Time     `json:"purchaseTime" bson:"purchaseTime"`
	Business     *BusinessT    `json:"business,omitempty" bson:"business,omitempty"`
}

type RealEstatePurchased struct {
	RealEstateId bson.ObjectID `json:"realEstateId" bson:"realEstateId"`
	PurchaseTime time.Time     `json:"purchaseTime" bson:"purchaseTime"`
	RealEstate   *RealEstateT  `json:"realEstate,omitempty" bson:"realEstate,omitempty"`
}

type CarPurchased struct {
	CarId        bson.ObjectID `json:"carId" bson:"carId"`
	PurchaseTime time.Time     `json:"purchaseTime" bson:"purchaseTime"`
	Car          *CarT         `json:"car,omitempty" bson:"car,omitempty"`
}
