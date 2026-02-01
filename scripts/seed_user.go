package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/alhazenlabs/SynthChef/db"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run scripts/seed_user.go <telegram_id>")
		return
	}

	telegramID := os.Args[1]

	mongoURI := os.Getenv("MONGO_URI")
	if mongoURI == "" {
		mongoURI = "mongodb://admin:password123@localhost:27017"
	}

	client, err := db.NewClient(mongoURI, "synthchef", "user_profiles")
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}
	defer client.Close(context.Background())

	profile := &db.UserProfile{
		UserID:         telegramID,
		Email:          "kashif.bilal.ali07@gmail.com",
		ProfileVersion: 1,
		Preferences: db.Preferences{
			DietType:            "non-vegetarian",
			Allergies:           []string{},
			Cuisines:            []string{"North Indian", "South Indian", "Mughlai"},
			LikedIngredients:    []string{"chicken", "fish", "mutton", "panner"},
			DislikedIngredients: []string{},
			SpiceLevel:          "low",
		},
		Cooking: db.CookingHabits{
			TypicalTimes: db.CookingTimes{
				Times: []db.CookingTime{"0 8 * * *"},
			},
			Frequency:  "6x_week",
			SkillLevel: "intermediate",
			Appliances: []string{"pressure_cooker", "otg", "microwave"},
		},
		Context: db.HealthContext{
			HealthGoals: []string{"fit", "high_protein"},
			FamilySize:  2,
			// BudgetPerMeal:  100.00,
			// LunchboxNeeded: true,
		},
	}

	err = client.SaveUserProfile(context.Background(), profile)
	if err != nil {
		log.Fatalf("Failed to save profile: %v", err)
	}

	fmt.Printf("Successfully seeded profile for Telegram ID: %s\n", telegramID)
}
