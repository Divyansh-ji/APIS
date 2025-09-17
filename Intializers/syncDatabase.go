package intializers

import "main/models"

func SyncDatabase() {
	DB.AutoMigrate(&models.Post{}) // this will create posts table if missing
}
