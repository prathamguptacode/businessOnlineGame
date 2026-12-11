package src

import (
	"log"
	"prathamguptacode/businessOnlineGame/src/config"
	"prathamguptacode/businessOnlineGame/src/controllers"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/logger"
)

func Server() {

	config.MongoConnect()

	app := fiber.New(fiber.Config{
		StructValidator: &structValidator{validate: validator.New()},
	})
	app.Use(logger.New())

	app.Get("/", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{"message": "Hello World!!, Welcome to business online go server"})
	})

	app.Post("/earn", controllers.Earn)
	app.Get("/global/stats", controllers.GlobalStats)
	app.Get("/stats/:email", controllers.Stats)
	app.Post("/auth", controllers.Signin)

	app.Get("/business", controllers.GlobalBusiness)
	app.Post("/business", controllers.BuyBusiness)

	app.Get("/realestate", controllers.GlobalEstate)
	app.Post("/realestate", controllers.BuyEstate)

	app.Get("/cars", controllers.GlobalCar)
	app.Post("/cars", controllers.BuyCar)

	app.Patch("/update", controllers.UpdateBalance)

	log.Fatal(app.Listen(":3000"))

}

type structValidator struct {
	validate *validator.Validate
}

func (v *structValidator) Validate(out any) error {
	return v.validate.Struct(out)
}
