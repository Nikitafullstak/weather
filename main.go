package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

// Структура для данных от API Open-Meteo
type WeatherResponse struct {
	Current struct {
		Temperature2m float64 `json:"temperature_2m"`
		RelativeHumidity2m int `json:"relative_humidity_2m"`
		WindSpeed10m  float64 `json:"wind_speed_10m"`
		WeatherCode   int     `json:"weather_code"`
	} `json:"current"`
}

// Координаты городов (широта, долгота)
var cities = map[string][2]float64{
	"москва":     {55.7558, 37.6173},
	"спб":        {59.9343, 30.3351},
	"питер":      {59.9343, 30.3351},
	"санкт-петербург": {59.9343, 30.3351},
	"новосибирск": {55.0084, 82.9357},
	"екатеринбург": {56.8389, 60.6057},
	"казань":     {55.7887, 49.1221},
	"сочи":       {43.5855, 39.7231},
	"владивосток": {43.1155, 131.8855},
}

// ASCII-карта погоды
func getASCIIWeatherMap(weatherCode int, temperature float64) string {
	// Выбираем символы в зависимости от погоды
	var sky, ground, decoration string
	
	switch {
	case weatherCode == 0: // Ясно
		sky = `    \ | /    
   -  ☀️  -   
    / | \    `
		ground = `   🌾🌾🌾   `
		decoration = "☀️ Солнечно ☀️"
	case weatherCode >= 1 && weatherCode <= 2: // Малооблачно
		sky = `    ☁️ ☁️    
   ☁️ ☀️ ☁️   
    ☁️ ☁️    `
		ground = `   🌾🌾🌾   `
		decoration = "🌤️ Переменная облачность 🌤️"
	case weatherCode == 3: // Пасмурно
		sky = `    ☁️☁️☁️    
   ☁️☁️☁️☁️☁️  
    ☁️☁️☁️    `
		ground = `   🌫️🌫️🌫️   `
		decoration = "☁️ Пасмурно ☁️"
	case weatherCode >= 51 && weatherCode <= 61: // Дождь
		sky = `    ☁️☁️☁️    
   ☁️🌧️☁️🌧️☁️ 
    ☁️🌧️☁️    `
		ground = `   💧💧💧   `
		decoration = "🌧️ Дождливо 🌧️"
	case weatherCode >= 71 && weatherCode <= 77: // Снег
		sky = `    ☁️☁️☁️    
   ☁️❄️☁️❄️☁️ 
    ☁️❄️☁️    `
		ground = `   ❄️❄️❄️   `
		decoration = "❄️ Снегопад ❄️"
	case weatherCode >= 95: // Гроза
		sky = `    ⚡☁️⚡    
   ☁️⚡☁️⚡☁️  
    ⚡☁️⚡    `
		ground = `   🌊🌊🌊   `
		decoration = "⛈️ Гроза! ⛈️"
	default:
		sky = `    ? ? ?    
   ? ? ? ? ?  
    ? ? ?    `
		ground = `   ...   `
		decoration = "🌈 Неизвестная погода 🌈"
	}
	
	// Добавляем температуру на карту
	temperatureStr := fmt.Sprintf("   %.0f°C   ", temperature)
	
	return fmt.Sprintf(`
┌─────────────────────────────────┐
│         🌍 ASCII-КАРТА         │
├─────────────────────────────────┤
│                                 │
%s
│                                 │
│            %s            │
│                                 │
│          %s          │
│                                 │
├─────────────────────────────────┤
│         %s         │
└─────────────────────────────────┘`, sky, temperatureStr, ground, decoration)
}

// Получение погоды с API
func getWeather(lat, lon float64) (*WeatherResponse, error) {
	url := fmt.Sprintf("https://api.open-meteo.com/v1/forecast?latitude=%.4f&longitude=%.4f&current=temperature_2m,relative_humidity_2m,wind_speed_10m,weather_code", lat, lon)
	
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	
	var weather WeatherResponse
	err = json.Unmarshal(body, &weather)
	return &weather, err
}

// Красивый вывод информации о погоде
func displayWeatherInfo(weather *WeatherResponse, cityName string) {
	fmt.Printf("\n📍 %s\n", strings.ToUpper(cityName))
	fmt.Println(strings.Repeat("=", 35))
	
	// Информация о погоде
	fmt.Printf("🌡️  Температура:  %.1f°C\n", weather.Current.Temperature2m)
	fmt.Printf("💧 Влажность:    %d%%\n", weather.Current.RelativeHumidity2m)
	fmt.Printf("💨 Ветер:        %.1f км/ч\n", weather.Current.WindSpeed10m)
	
	// Эмодзи погоды
	weatherEmoji := getWeatherEmoji(weather.Current.WeatherCode)
	fmt.Printf("🌈 Состояние:    %s\n", weatherEmoji)
	
	// Совет дня
	fmt.Printf("\n💡 Совет: %s\n", getAdvice(weather.Current.Temperature2m, weather.Current.WeatherCode))
	fmt.Println(strings.Repeat("=", 35))
}

// Эмодзи для типа погоды
func getWeatherEmoji(code int) string {
	switch {
	case code == 0:
		return "☀️ Ясно"
	case code >= 1 && code <= 2:
		return "🌤️ Облачно"
	case code == 3:
		return "☁️ Пасмурно"
	case code >= 51 && code <= 61:
		return "🌧️ Дождь"
	case code >= 71 && code <= 77:
		return "❄️ Снег"
	case code >= 95:
		return "⛈️ Гроза"
	default:
		return "🌈 Обычная"
	}
}

// Советы в зависимости от погоды
func getAdvice(temp float64, code int) string {
	if code >= 51 && code <= 61 {
		return "Не забудьте зонт! ☔"
	}
	if code >= 71 && code <= 77 {
		return "Оденьтесь теплее! 🧣"
	}
	if temp > 25 {
		return "Пейте больше воды! 💧"
	}
	if temp < 0 {
		return "На улице холодно! 🧤"
	}
	if code == 0 {
		return "Отличная погода для прогулки! 🚶"
	}
	return "Хорошего дня! 😊"
}

// Функция помощи
func showHelp() {
	fmt.Println(`
┌─────────────────────────────────────────────────┐
│              WEATHER CLI v1.0                   │
├─────────────────────────────────────────────────┤
│ Использование:                                   │
│   go run main.go [город]                         │
│                                                  │
│ Примеры:                                         │
│   go run main.go москва                          │
│   go run main.go спб                             │
│   go run main.go сочи                            │
│                                                  │
│ Доступные города:                                │
│   москва, спб, новосибирск, екатеринбург,       │
│   казань, сочи, владивосток                      │
└─────────────────────────────────────────────────┘
	`)
}

func main() {
	// Проверяем аргументы командной строки
	if len(os.Args) < 2 {
		fmt.Println("❌ Ошибка: не указан город!")
		showHelp()
		return
	}
	
	if os.Args[1] == "-h" || os.Args[1] == "--help" {
		showHelp()
		return
	}
	
	// Получаем название города
	cityName := strings.ToLower(os.Args[1])
	
	// Ищем координаты города
	coords, exists := cities[cityName]
	if !exists {
		fmt.Printf("❌ Город '%s' не найден в базе!\n", cityName)
		fmt.Println("\nДоступные города:")
		for city := range cities {
			fmt.Printf("  • %s\n", city)
		}
		return
	}
	
	// Получаем погоду
	fmt.Println("\n🌍 Загрузка данных о погоде...")
	weather, err := getWeather(coords[0], coords[1])
	if err != nil {
		fmt.Printf("❌ Ошибка при получении погоды: %v\n", err)
		return
	}
	
	// Выводим ASCII-карту
	fmt.Println(getASCIIWeatherMap(weather.Current.WeatherCode, weather.Current.Temperature2m))
	
	// Выводим информацию о погоде
	displayWeatherInfo(weather, cityName)
}