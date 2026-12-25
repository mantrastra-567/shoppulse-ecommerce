package config

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Config struct {
	Port             string
	PublicBaseURL    string
	MongoURI         string
	MongoDBName      string
	JWTSecret        string
	RedisHost        string
	RedisPort        int
	RedisPassword    string
	RedisDisabled    bool
	CORSOrigins      []string
	MediaProvider    string
	CloudinaryName   string
	CloudinaryKey    string
	CloudinarySecret string
}

var AppConfig *Config
var MongoDB *mongo.Database
var RedisClient *redis.Client
var redisAvailable bool

func Load() *Config {
	_ = godotenv.Load()
	port := strings.TrimSpace(getEnv("PORT", "5101"))
	if port == "" {
		port = "5101"
	}

	redisPort, err := strconv.Atoi(strings.TrimSpace(getEnv("REDIS_PORT", "6379")))
	if err != nil || redisPort <= 0 {
		redisPort = 6379
	}

	rawOrigins := strings.Split(getEnv("CORS_ORIGINS", "http://localhost:3101,http://localhost:4101"), ",")
	corsOrigins := make([]string, 0, len(rawOrigins))
	for _, o := range rawOrigins {
		if trimmed := strings.TrimSpace(o); trimmed != "" {
			corsOrigins = append(corsOrigins, trimmed)
		}
	}

	AppConfig = &Config{
		Port:             port,
		PublicBaseURL:    strings.TrimSpace(getEnv("PUBLIC_BASE_URL", "http://localhost:"+port)),
		MongoURI:         strings.TrimSpace(getEnv("MONGO_URI", "mongodb://127.0.0.1:27017")),
		MongoDBName:      strings.TrimSpace(getEnv("MONGO_DB", "shoppulse_ecommerce")),
		JWTSecret:        getEnv("JWT_SECRET", "local_dev_jwt_secret_change_me"),
		RedisHost:        strings.TrimSpace(getEnv("REDIS_HOST", "127.0.0.1")),
		RedisPort:        redisPort,
		RedisPassword:    os.Getenv("REDIS_PASSWORD"),
		RedisDisabled:    strings.EqualFold(strings.TrimSpace(getEnv("REDIS_DISABLED", "false")), "true"),
		CORSOrigins:      corsOrigins,
		MediaProvider:    strings.ToLower(strings.TrimSpace(getEnv("MEDIA_PROVIDER", "local"))),
		CloudinaryName:   strings.TrimSpace(os.Getenv("CLOUDINARY_CLOUD_NAME")),
		CloudinaryKey:    strings.TrimSpace(os.Getenv("CLOUDINARY_API_KEY")),
		CloudinarySecret: strings.TrimSpace(os.Getenv("CLOUDINARY_API_SECRET")),
	}
	return AppConfig
}

func ConnectDB() error {
	if AppConfig == nil {
		Load()
	}
	if AppConfig.MongoURI == "" {
		return fmt.Errorf("MONGO_URI is empty. Copy backend/.env.example to backend/.env and start MongoDB with 'docker compose up -d'")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(AppConfig.MongoURI).SetServerSelectionTimeout(5*time.Second))
	if err != nil {
		return fmt.Errorf("MongoDB connect failed (%v). Start MongoDB via 'docker compose up -d' or check MONGO_URI", err)
	}
	if err := client.Ping(ctx, nil); err != nil {
		return fmt.Errorf("MongoDB unreachable at %s (%v). Run 'docker compose up -d' or check MONGO_URI in backend/.env", AppConfig.MongoURI, err)
	}
	MongoDB = client.Database(AppConfig.MongoDBName)
	log.Printf("[DB] Connected to MongoDB (%s)", AppConfig.MongoDBName)
	return nil
}

func ConnectRedis() error {
	if AppConfig == nil {
		Load()
	}
	if AppConfig.RedisDisabled {
		redisAvailable = false
		RedisClient = nil
		log.Println("[Redis] Disabled via REDIS_DISABLED=true (single-server mode)")
		return nil
	}

	client := redis.NewClient(&redis.Options{
		Addr:        fmt.Sprintf("%s:%d", AppConfig.RedisHost, AppConfig.RedisPort),
		Password:    AppConfig.RedisPassword,
		DialTimeout: 3 * time.Second,
	})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		log.Printf("[Redis] Unavailable at %s:%d (%v) — continuing in single-server mode", AppConfig.RedisHost, AppConfig.RedisPort, err)
		_ = client.Close()
		RedisClient = nil
		redisAvailable = false
		return nil
	}

	RedisClient = client
	redisAvailable = true
	log.Printf("[Redis] Connected (%s:%d)", AppConfig.RedisHost, AppConfig.RedisPort)
	return nil
}

func IsRedisAvailable() bool {
	return redisAvailable && RedisClient != nil
}

func GetCollection(name string) *mongo.Collection {
	if MongoDB == nil {
		log.Panicf("[DB] GetCollection(%q) called before ConnectDB()", name)
	}
	return MongoDB.Collection(name)
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}