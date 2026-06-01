package display

import (
	"fmt"
	"io"

	"github.com/FerRiosCosta/weather-cli/internal/api"
)

// Weather prints a formatted weather summary to w.
func Weather(w io.Writer, data *api.WeatherResponse) {
	fmt.Fprintf(w, "City:        %s\n", data.City)
	fmt.Fprintf(w, "Temperature: %.1f°C\n", data.Temperature)
	fmt.Fprintf(w, "Conditions:  %s\n", data.Description)
}
