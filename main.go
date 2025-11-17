package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"slices"
	"time"
)

type Vacancy struct {
	Name string `json:"name"`
	Url  string `json:"alternate_url"`
}

type Response struct {
	Items       []Vacancy `json:"items"`
	Pages       int       `json:"pages"`
	CurrentPage int       `json:"page"`
}

func getVacancies(text string, page int) (Response, error) {
	url := fmt.Sprintf("https://api.hh.ru/vacancies?text=%s&per_page=100&page=%d", text, page)

	resp, err := http.Get(url)
	if err != nil {
		return Response{}, fmt.Errorf("Ошибка: %s\n", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Response{}, fmt.Errorf("Ошибка: статус код %d\n", resp.StatusCode)
	}

	var res Response
	decoder := json.NewDecoder(resp.Body)
	if err := decoder.Decode(&res); err != nil {
		fmt.Println(err)
	}

	return res, nil
}

func writeToFile(data []Vacancy) error {
	currentTime := time.Now().Unix()
	filename := fmt.Sprintf("vacancies_%d.json", currentTime)

	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("Ошибка создания файла: %w", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")

	if err := encoder.Encode(data); err != nil {
		return fmt.Errorf("Ошибка кодирования JSON: %w", err)
	}

	return nil
}

func main() {
	var vacancyList []Vacancy
	var text string = "golang"
	var page int = 0

	for {
		data, err := getVacancies(text, page)
		if err != nil || len(data.Items) == 0 {
			fmt.Println(err)
			break
		}

		vacancyList = slices.Concat(vacancyList, data.Items)
		page = data.CurrentPage + 1

		if page >= data.Pages {
			break
		}
	}

	if len(vacancyList) > 0 {
		if err := writeToFile(vacancyList); err != nil {
			fmt.Println(err)
		}
	}
}
