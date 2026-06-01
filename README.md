# weather-cli
 
A simple command-line tool written in Go that fetches current weather conditions for any city using the [OpenWeatherMap API](https://openweathermap.org/api).
 
Built as a practical example for the blog post [Go packages and modules explained](#) — demonstrating clean project structure, package separation, and idiomatic Go.
 
---
 
## Example output
 
```
City:        Asuncion
Temperature: 28.4°C
Conditions:  partly cloudy
```
 
---
 
## Project structure
 
```
weather-cli/
├── go.mod
├── go.sum
├── cmd/
│   └── weather/
│       └── main.go          ← entry point, wires dependencies
└── internal/
    ├── api/
    │   └── api.go           ← HTTP client for OpenWeatherMap API
    └── display/
        └── display.go       ← formats and prints weather output
```
 
- `cmd/` — runnable binary entry point. Thin wiring only, no business logic.
- `internal/api/` — handles HTTP requests and JSON decoding. Private to this module.
- `internal/display/` — handles output formatting. Swap this to change how results look.
---
 
## Prerequisites
 
- [Go 1.21+](https://go.dev/dl)
- A free API key from [OpenWeatherMap](https://openweathermap.org/appid)
---
 
## Installation
 
Clone the repo and build the binary:
 
```bash
git clone https://github.com/yourname/weather-cli.git
cd weather-cli
go build -o weather ./cmd/weather
```
 
Or run it directly without building:
 
```bash
go run ./cmd/weather <city>
```
 
---
 
## Configuration
 
The API key is read from an environment variable. Set it before running:
 
```bash
export WEATHER_API_KEY=your_api_key_here
```
 
You can get a free API key by signing up at [openweathermap.org](https://openweathermap.org/appid). Note that new keys can take up to 10 minutes to activate.
 
---
 
## Usage
 
```bash
# Basic usage
weather Asuncion
 
# Multi-word city names — wrap in quotes
weather "New York"
weather "Buenos Aires"
```
 
### Usage error
 
If you forget to pass a city:
 
```
usage: weather <city>
```
 
If the API key is missing:
 
```
ERROR failed to get weather  error="WEATHER_API_KEY environment variable is required"
```
 
---
 
## Running tests
 
```bash
go test ./...
```
 
---
 
## How it works
 
1. `main.go` reads the city from `os.Args` and the API key from the environment
2. `api.NewClient` creates an HTTP client configured with the API key
3. `api.GetWeather` calls the OpenWeatherMap API and decodes the nested JSON response into a clean `WeatherResponse` struct
4. `display.Weather` prints the result to stdout
The API returns temperature in Celsius (`units=metric`). To switch to Fahrenheit, change `units=metric` to `units=imperial` in `api.go`.
 
---
 
## Things worth noting in the code
 
**Nested JSON decoding** — the OpenWeatherMap API returns nested JSON (`main.temp`, `weather[0].description`). The code uses an internal `apiResponse` struct to decode the raw response, then maps it to a clean `WeatherResponse` for callers. This decouples the API's shape from the rest of the code.
 
**Defensive slice access** — `raw.Weather` is a slice. The code checks `len(raw.Weather) > 0` before accessing `[0]` to avoid a runtime panic if the API ever returns an empty array.
 
**Constructor pattern** — `api.NewClient(apiKey)` follows Go's `New<TypeName>` convention. It initializes the HTTP client once so it's reused across requests (connection pooling).
 
---
 
## Extending this project
 
**Add a new output format (JSON)**
 
Create `internal/display/json.go` with a `JSON(w io.Writer, data *api.WeatherResponse)` function. Nothing else changes.
 
**Add a new weather provider**
 
Create `internal/api/provider2.go` with its own `Client` and `GetWeather`. The `display` package doesn't care where the data came from.
 
**Add a forecast endpoint**
 
Add a `GetForecast(ctx, city)` method to the existing `Client` in `internal/api/api.go`.
 
---
 
## License
 
MIT


