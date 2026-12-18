package algo

import (
	"encoding/csv"
	"os"
	"strconv"
)

const NMAX = 600

type Destination struct {
	PlaceID       int     `json:"place_id"`
	Name          string  `json:"name"`
	Category      string  `json:"category"`
	City          string  `json:"city"`
	Rating        float64 `json:"rating"`
	InitialVisits int     `json:"initial_visits"`
	GrowthRate    float64 `json:"growth_rate"`
}

type DestinationStore struct {
	Items [NMAX]Destination
	Count int
}

func LoadDestinations(withIDPath string, ratingPath string) (DestinationStore, error) {
	var store DestinationStore

	visitCounts := make(map[int]int)
	ratingFile, err := os.Open(ratingPath)
	if err != nil {
		return store, err
	}
	defer ratingFile.Close()

	ratingReader := csv.NewReader(ratingFile)
	ratingRows, err := ratingReader.ReadAll()
	if err != nil {
		return store, err
	}

	for i := 1; i < len(ratingRows); i++ {
		if len(ratingRows[i]) < 2 {
			continue
		}
		placeID, errConv := strconv.Atoi(ratingRows[i][1])
		if errConv == nil {
			visitCounts[placeID] = visitCounts[placeID] + 1
		}
	}

	infoFile, err := os.Open(withIDPath)
	if err != nil {
		return store, err
	}
	defer infoFile.Close()

	infoReader := csv.NewReader(infoFile)
	infoRows, err := infoReader.ReadAll()
	if err != nil {
		return store, err
	}

	// Cari indeks kolom secara dinamis agar aman jika urutan kolom berbeda.
	idxID, idxName, idxCat, idxCity, idxRating := 0, 1, 3, 4, 6
	for col := 0; col < len(infoRows[0]); col++ {
		switch infoRows[0][col] {
		case "Place_Id":
			idxID = col
		case "Place_Name":
			idxName = col
		case "Category":
			idxCat = col
		case "City":
			idxCity = col
		case "Rating":
			idxRating = col
		}
	}

	for i := 1; i < len(infoRows) && store.Count < NMAX; i++ {
		row := infoRows[i]
		if len(row) <= idxRating {
			continue
		}
		placeID, errID := strconv.Atoi(row[idxID])
		rating, errRating := strconv.ParseFloat(row[idxRating], 64)
		if errID != nil || errRating != nil {
			continue
		}

		visits := visitCounts[placeID]
		if visits == 0 {
			visits = 100
		}
		rate := rating / 100.0
		if rate <= 0 {
			rate = 0.02
		}

		store.Items[store.Count] = Destination{
			PlaceID:       placeID,
			Name:          row[idxName],
			Category:      row[idxCat],
			City:          row[idxCity],
			Rating:        rating,
			InitialVisits: visits,
			GrowthRate:    rate,
		}
		store.Count = store.Count + 1
	}

	return store, nil
}