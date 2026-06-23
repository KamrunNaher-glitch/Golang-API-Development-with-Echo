package server

import (
	"golang-api-echo/Internal/config"
	"github.com/labstack/echo/v5"
	"github.com/go-playground/validator"
	"gorm.io/gorm"
)

type CustomValidator struct {
	validator *validator.Validate
}

func (cv *CustomValidator) Validate(i interface{}) error {
	return cv.validator.Struct(i)
}
func Start(db *gorm.DB, cfg *config.Config) {
	db.AutoMigrate()

	e := echo.New()
	e.Validator = &CustomValidator{validator: validator.New()}
	// middleWare 
	// e.Use(middleware.RequestLogger())

	e.GET("/health", func(c *echo.Context) error {
		return c.JSON(200, map[string]string{"status": "ok"})
	})
	// Routes

	// user.RegisterRoutes(e, db, cfg)
	// mango.RegisterRoutes(e, db, cfg)
	// order.RegisterRoutes(e, db, cfg)

	e.Start(":" + cfg.Port)
}
