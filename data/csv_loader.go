package data

import (
	"encoding/csv"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

const DATA_DIR = "data/csv"
const BASE_URL = "https://www.football-data.co.uk/mmz4281"

func ReadCSV(path string) ([][]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}

	defer file.Close()

	reader := csv.NewReader(file)
	reader.FieldsPerRecord = -1

	return reader.ReadAll()
}

func DownloadCSV(url, path string) error {
	client := http.Client{
		Timeout: 30 * time.Second,
	}

	request, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return err
	}

	request.Header.Set("User-Agent", "predict/0.1")
	request.Header.Set("Accept", "text/csv, */*")

	response, err := client.Do(request)

	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP error: %d", response.StatusCode)
	}

	file, err := os.Create(path + ".tmp")
	if err != nil {
		return err
	}

	_, err = io.Copy(file, response.Body)
	closeErr := file.Close()

	if err != nil {
		os.Remove(path + ".tmp")
		return err
	}

	if closeErr != nil {
		os.Remove(path + ".tmp")
		return closeErr
	}

	return os.Rename(path+".tmp", path)
}

func LoadAllCSVs() (map[string][][]string, error) {
	seasons := make(map[string][][]string)

	err := os.MkdirAll(DATA_DIR, 0755)
	if err != nil {
		return nil, err
	}

	for year := 1993; year <= 2026; year++ {
		season := fmt.Sprintf("%d-%d", year, year+1)

		code := fmt.Sprintf(
			"%02d%02d",
			year%100,
			(year+1)%100,
		)

		path := filepath.Join(DATA_DIR, season+".csv")
		url := fmt.Sprintf("%s/%s/E0.csv", BASE_URL, code)

		_, err := os.Stat(path)

		if os.IsNotExist(err) {
			fmt.Printf("Downloading %s...\n", season)

			if err := DownloadCSV(url, path); err != nil {
				return nil, fmt.Errorf("%s: %w", season, err)
			}
		} else if err != nil {
			return nil, err
		}

		records, err := ReadCSV(path)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", season, err)
		}

		seasons[season] = records

		fmt.Printf("Loaded %s\n", season)
	}

	return seasons, nil
}
