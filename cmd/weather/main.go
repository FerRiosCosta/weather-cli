package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/FerRiosCosta/weather-cli/internal/api"
	"github.com/FerRiosCosta/weather-cli/internal/display"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: weather <city>")
		os.Exit(1)
	}

	city := os.Args[1]
	apiKey := os.Getenv("WEATHER_API_KEY")
	if apiKey == "" {
		slog.Error("WEATHER_API_KEY environment variable is required")
		os.Exit(1)
	}

	client := api.NewClient(apiKey)

	weather, err := client.GetWeather(context.Background(), city)
	if err != nil {
		slog.Error("failed to get weather", "city", city, "error", err)
		os.Exit(1)
	}

	display.Weather(os.Stdout, weather)
}
