package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"time"
)

// Структуры данных (DTO)
type ElementInput struct {
	ElementID   int     `json:"element_id"`
	Temperature float64 `json:"temperature"`
}

type ForecastInput struct {
	ForecastID int            `json:"forecast_id"`
	Volume     float64        `json:"volume"`
	Elements   []ElementInput `json:"elements"`
}

type ResultItem struct {
	ElementID int     `json:"element_id"`
	Weight    float64 `json:"weight"`
}

type CallbackPayload struct {
	Token   string       `json:"token"`
	Results []ResultItem `json:"results"`
}

func main() {
	http.HandleFunc("/calc", handleCalc)
	fmt.Println("Go Async Service started on :8080")
	http.ListenAndServe(":8080", nil)
}

func handleCalc(w http.ResponseWriter, r *http.Request) {
	// 1. Читаем входные данные
	var input ForecastInput
	json.NewDecoder(r.Body).Decode(&input)

	// Отвечаем Django сразу, что приняли задачу
	w.WriteHeader(http.StatusOK)
	go processCalculation(input) // Запускаем в отдельном потоке (goroutine)
}

func processCalculation(input ForecastInput) {
	fmt.Printf("Start calculation for Forecast %d...\n", input.ForecastID)

	// 2. Имитация бурной деятельности (задержка 10 секунд)
	time.Sleep(10 * time.Second)

	// 3. Расчет (та же формула или рандом)
	var results []ResultItem
	for _, el := range input.Elements {
		// Формула: temp / 100 * volume / 10 * 0.2 (как было в python)
		// Или добавим рандом для интереса
		weight := (el.Temperature/100)*(input.Volume/10)*0.2 + rand.Float64()
		
		results = append(results, ResultItem{
			ElementID: el.ElementID,
			Weight:    weight,
		})
	}

	// 4. Отправка результата обратно в Django (22-й метод)
	payload := CallbackPayload{
		Token:   "SECRET_8",
		Results: results,
	}
	jsonData, _ := json.Marshal(payload)

	// Адрес 'django' - это имя контейнера в docker-compose
	url := fmt.Sprintf("http://django:8000/api/forecasts/%d/set_async_result/", input.ForecastID)
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))

	if err != nil {
		fmt.Printf("Error sending callback: %v\n", err)
	} else {
		fmt.Printf("Callback sent for Forecast %d. Status: %s\n", input.ForecastID, resp.Status)
	}
}