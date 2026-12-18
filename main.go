package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	"tubes-aka-111/algo"
)

var store algo.DestinationStore

func main() {
	var err error
	store, err = algo.LoadDestinations("data/tourism_with_id.csv", "data/tourism_rating.csv")
	if err != nil {
		log.Fatalf("Gagal memuat dataset: %v", err)
	}
	log.Printf("Berhasil memuat %d destinasi wisata.", store.Count)

	fs := http.FileServer(http.Dir("web"))
	http.Handle("/", fs)
	http.HandleFunc("/api/destinations", handleDestinations)
	http.HandleFunc("/api/benchmark", handleBenchmark)

	addr := ":8080"
	log.Printf("Server berjalan di http://localhost%s", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatal(err)
	}
}

func handleDestinations(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	items := store.Items[0:store.Count]
	_ = json.NewEncoder(w).Encode(items)
}

func handleBenchmark(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	placeID, _ := strconv.Atoi(r.URL.Query().Get("place_id"))
	scenario := r.URL.Query().Get("scenario")
	if scenario == "" {
		scenario = "average"
	}

	sizesParam := r.URL.Query().Get("sizes")
	if sizesParam == "" {
		sizesParam = "1,10,50,100,500,1000,2500,5000,10000"
	}

	parts := strings.Split(sizesParam, ",")
	sizes := make([]int, 0, len(parts))
	for _, p := range parts {
		val, err := strconv.Atoi(strings.TrimSpace(p))
		if err == nil && val > 0 {
			sizes = append(sizes, val)
		}
	}

	var chosen algo.Destination
	found := false
	for i := 0; i < store.Count; i++ {
		if store.Items[i].PlaceID == placeID {
			chosen = store.Items[i]
			found = true
		}
	}
	if !found && store.Count > 0 {
		chosen = store.Items[0]
	}

	res := algo.RunBenchmark(chosen, sizes, scenario)
	if err := json.NewEncoder(w).Encode(res); err != nil {
		http.Error(w, fmt.Sprintf("encode error: %v", err), http.StatusInternalServerError)
	}
}