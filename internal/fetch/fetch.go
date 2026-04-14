package fetch

import (
	"encoding/json"
	"groupiefilters/internal/models"
	"net/http"
	"sync"
)

// fetch all data
func FetchAllData() (models.DataStore, error) {
	var wg sync.WaitGroup
	var mu sync.Mutex
	var result models.DataStore
	var fetchErr error

	wg.Add(4)
	
	go func() {
		defer wg.Done()
		data, err := fetchArtists()
		if err != nil {
			mu.Lock()
			fetchErr = err
			mu.Unlock()
			return
		}
		mu.Lock()
		result.Artists = data
		mu.Unlock()
	}()

	go func() {
		defer wg.Done()
		data, err := fetchLocations()
		if err != nil {
			mu.Lock()
			fetchErr = err
			mu.Unlock()
			return
		}
		mu.Lock()
		result.Locations = data
		mu.Unlock()
	}()

	go func() {
		defer wg.Done()
		data, err := fetchDates()
		if err != nil {
			mu.Lock()
			fetchErr = err
			mu.Unlock()
			return
		}
		mu.Lock()
		result.Dates = data
		mu.Unlock()
	}()

	go func() {
		defer wg.Done()
		data, err := fetchRelation()
		if err != nil {
			mu.Lock()
			fetchErr = err
			mu.Unlock()
			return
		}
		mu.Lock()
		result.Relation = data
		mu.Unlock()
	}()

	wg.Wait()

	return result, fetchErr
}

// fetch artists
func fetchArtists() ([]models.Artist, error) {
	res, err := http.Get("https://groupietrackers.herokuapp.com/api/artists")
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	var result []models.Artist
	err = json.NewDecoder(res.Body).Decode(&result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// fetch locations
func fetchLocations() ([]models.Locations, error) {
	res, err := http.Get("https://groupietrackers.herokuapp.com/api/locations")
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	var wraper models.LocationsIndex
	err = json.NewDecoder(res.Body).Decode(&wraper)
	if err != nil {
		return nil, err
	}
	return wraper.Index, nil
}

// fetch dates
func fetchDates() ([]models.Dates, error) {
	res, err := http.Get("https://groupietrackers.herokuapp.com/api/dates")
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	var wraper models.DateIndex
	err = json.NewDecoder(res.Body).Decode(&wraper)
	if err != nil {
		return nil, err
	}
	return wraper.Index, nil
}

// fetch relation
func fetchRelation() ([]models.Relation, error) {
	res, err := http.Get("https://groupietrackers.herokuapp.com/api/relation")
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	var wraper models.RelationIndex
	err = json.NewDecoder(res.Body).Decode(&wraper)
	if err != nil {
		return nil, err
	}
	return wraper.Index, nil
}