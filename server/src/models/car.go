package models

import "go.mongodb.org/mongo-driver/v2/bson"

type CarT struct {
	Id           bson.ObjectID `json:"_id,omitempty" bson:"_id,omitempty"`
	Name         string        `json:"name" bson:"name" validate:"required"`
	Description  string        `json:"description" bson:"description"`
	Investment   float64       `json:"investment" bson:"investment" validate:"required"`
	ReturnTime   string        `json:"returnTime" bson:"returnTime" validate:"required"`
	ReturnAmount float64       `json:"returnAmount" bson:"returnAmount" validate:"required"`
	Image        string        `json:"image" bson:"image"`
}
