package main

import "os"

type Config struct{ Port, MongoURI, MongoDBName, GeminiURL, GeminiAPIKey string }

func LoadConfigFromEnv() Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	return Config{Port: port, MongoURI: getEnv("MONGO_URI", "mongodb://localhost:27017"), MongoDBName: getEnv("MONGO_DB", "emailgen"), GeminiURL: getEnv("GEMINI_API_URL", "https://api.example.com/v1/generate"), GeminiAPIKey: os.Getenv("GEMINI_API_KEY")}
}
func getEnv(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
