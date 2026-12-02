package config
import "os"

type Config struct  {
	Port string
	IngestAPIkey string
}
func Load() Config {
	return Config{
		Port:         getEnv("PORT", "8080"),
		IngestAPIkey: getEnv("INGEST_API_KEY", ""), 
	}

}
func getEnv(key, fallback string) string {
	 val := os.Getenv(key)
	 if val != ""{
		return val
	 }
	 return fallback
}