package database

import (
	"go-crud/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() {
	// Load the configuration (as you requested, no changes here)
	config.LoadConfig()

	// Now we can use the config.Database values directly to build the DSN string
	dsn := "host=" + config.Database.Host + 
       " user=" + config.Database.Username + 
       " password=" + config.Database.Password + 
       " dbname=" + config.Database.DBName + 
       " port=" + config.Database.Port + 
       " sslmode=" + config.Database.SSLMode + 
       " TimeZone=Asia/Kolkata"


	// Connect to the database
	var dbErr error
	DB, dbErr = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if dbErr != nil {
		panic("failed to connect to database")
	}

}
