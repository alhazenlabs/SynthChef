package db

import (
	"context"
	"fmt"

	// "log"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type UserProfile struct {
	ID             bson.ObjectID `bson:"_id,omitempty"`
	UserID         string        `bson:"user_id"`
	Email          string        `bson:"email"`
	ProfileVersion int           `bson:"profile_version"`
	Preferences    Preferences   `bson:"preferences"`
	Cooking        CookingHabits `bson:"cooking"`
	Context        HealthContext `bson:"context"`
	AISessions     []AISession   `bson:"ai_sessions"`
	UpdatedAt      time.Time     `bson:"updated_at"`
}

type Preferences struct {
	DietType            string   `bson:"diet_type"`
	Allergies           []string `bson:"allergies"`
	Cuisines            []string `bson:"cuisines"`
	LikedIngredients    []string `bson:"liked_ingredients"`
	DislikedIngredients []string `bson:"disliked_ingredients"`
	SpiceLevel          string   `bson:"spice_level"`
}

type CookingHabits struct {
	TypicalTimes CookingTimes `bson:"typical_times"`
	Frequency    string       `bson:"frequency"`
	SkillLevel   string       `bson:"skill_level"`
	Appliances   []string     `bson:"appliances"`
}

type CookingTimes struct {
	Times []CookingTime `bson:"times"`
}

type CookingTime string

type HealthContext struct {
	HealthGoals []string `bson:"health_goals"`
	FamilySize  int      `bson:"family_size"`
	// BudgetPerMeal  float64  `bson:"budget_per_meal"`
	// LunchboxNeeded bool     `bson:"lunchbox_needed"`
}

type AISession struct {
	Timestamp       time.Time `bson:"timestamp"`
	PromptUsed      string    `bson:"prompt_used"`
	GeneratedRecipe string    `bson:"generated_recipe"`
	Feedback        Feedback  `bson:"feedback"`
}

type Feedback struct {
	Rating int    `bson:"rating"`
	Notes  string `bson:"notes"`
}

func (p *UserProfile) ContextString() string {
	if p == nil {
		return ""
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("- Diet: %s\n", p.Preferences.DietType))
	if len(p.Preferences.Allergies) > 0 {
		sb.WriteString(fmt.Sprintf("- Allergies: %s\n", strings.Join(p.Preferences.Allergies, ", ")))
	}
	if len(p.Preferences.Cuisines) > 0 {
		sb.WriteString(fmt.Sprintf("- Cuisines: %s\n", strings.Join(p.Preferences.Cuisines, ", ")))
	}
	if len(p.Preferences.LikedIngredients) > 0 {
		sb.WriteString(fmt.Sprintf("- Likes: %s\n", strings.Join(p.Preferences.LikedIngredients, ", ")))
	}
	if len(p.Preferences.DislikedIngredients) > 0 {
		sb.WriteString(fmt.Sprintf("- Dislikes: %s\n", strings.Join(p.Preferences.DislikedIngredients, ", ")))
	}
	sb.WriteString(fmt.Sprintf("- Skill Level: %s\n", p.Cooking.SkillLevel))
	if len(p.Cooking.Appliances) > 0 {
		sb.WriteString(fmt.Sprintf("- Appliances: %s\n", strings.Join(p.Cooking.Appliances, ", ")))
	}
	if len(p.Context.HealthGoals) > 0 {
		sb.WriteString(fmt.Sprintf("- Goals: %s\n", strings.Join(p.Context.HealthGoals, ", ")))
	}

	return sb.String()
}

type Client struct {
	client     *mongo.Client
	collection *mongo.Collection
}

func NewClient(uri, dbName, collectionName string) (*Client, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to mongodb: %w", err)
	}

	// Ping the primary
	if err := client.Ping(ctx, nil); err != nil {
		return nil, fmt.Errorf("failed to ping mongodb: %w", err)
	}

	collection := client.Database(dbName).Collection(collectionName)
	return &Client{client: client, collection: collection}, nil
}

func (c *Client) GetUserProfile(ctx context.Context, userID string) (*UserProfile, error) {
	var profile UserProfile
	err := c.collection.FindOne(ctx, bson.M{"user_id": userID}).Decode(&profile)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil // Not found
		}
		return nil, err
	}
	return &profile, nil
}

func (c *Client) SaveUserProfile(ctx context.Context, profile *UserProfile) error {
	profile.UpdatedAt = time.Now()
	opts := options.UpdateOne().SetUpsert(true)
	filter := bson.M{"user_id": profile.UserID}
	update := bson.M{"$set": profile}

	_, err := c.collection.UpdateOne(ctx, filter, update, opts)
	return err
}

func (c *Client) Close(ctx context.Context) error {
	return c.client.Disconnect(ctx)
}
