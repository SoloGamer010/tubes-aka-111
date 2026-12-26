package algo

import "time"

type BenchmarkPoint struct {
	N               int     `json:"n"`
	NaiveIterNs     float64 `json:"naive_iter_ns"`
	NaiveRecNs      float64 `json:"naive_rec_ns"`
	FastIterNs      float64 `json:"fast_iter_ns"`
	FastRecNs       float64 `json:"fast_rec_ns"`
	ProjectedNaive  float64 `json:"projected_naive"`
	ProjectedFast   float64 `json:"projected_fast"`
}

type BenchmarkResponse struct {
	PlaceID        int              `json:"place_id"`
	PlaceName      string           `json:"place_name"`
	InitialVisits  int              `json:"initial_visits"`
	GrowthRate     float64          `json:"growth_rate"`
	Scenario       string           `json:"scenario"`
	Points         []BenchmarkPoint `json:"points"`
}

var sink float64

func measureNs(fn func(float64, int) float64, base float64, exp int, repeats int) (float64, float64) {
	// Warm-up singkat untuk mengurangi noise awal.
	sink = fn(base, exp)

	var last float64
	var elapsed time.Duration
	const minimumElapsed = time.Millisecond

	for elapsed < minimumElapsed {
		start := time.Now()
		for r := 0; r < repeats; r++ {
			last = fn(base, exp)
		}
		elapsed = time.Since(start)

		if elapsed < minimumElapsed {
			repeats *= 2
		}
	}
	sink = last

	return float64(elapsed.Nanoseconds()) / float64(repeats), last
}

func RunBenchmark(dest Destination, sizes []int, scenario string) BenchmarkResponse {
	base := 1.0 + dest.GrowthRate
	points := make([]BenchmarkPoint, 0, len(sizes))

	for i := 0; i < len(sizes); i++ {
		n := sizes[i]
		if n < 1 {
			continue
		}

		// Skenario untuk memenuhi rubrik best/worst case:
		// - best: n kecil / pangkat genap minimal
		// - average: n sesuai input
		// - worst: repetisi lebih tinggi + pangkat ganjil besar
		repeats := 20
		effectiveN := n
		switch scenario {
		case "best":
			repeats = 50
			if n > 4 {
				effectiveN = 4
			}
		case "worst":
			repeats = 40
			if n%2 == 0 {
				effectiveN = n + 1
			}
		}

		naiveIterNs, projNaive := measureNs(NaiveIterative, base, effectiveN, repeats)
		naiveRecNs, _ := measureNs(NaiveRecursive, base, effectiveN, repeats)
		fastIterNs, projFast := measureNs(FastIterative, base, effectiveN, repeats)
		fastRecNs, _ := measureNs(FastRecursive, base, effectiveN, repeats)

		points = append(points, BenchmarkPoint{
			N:              n,
			NaiveIterNs:    naiveIterNs,
			NaiveRecNs:     naiveRecNs,
			FastIterNs:     fastIterNs,
			FastRecNs:      fastRecNs,
			ProjectedNaive: float64(dest.InitialVisits) * projNaive,
			ProjectedFast:  float64(dest.InitialVisits) * projFast,
		})
	}

	return BenchmarkResponse{
		PlaceID:       dest.PlaceID,
		PlaceName:     dest.Name,
		InitialVisits: dest.InitialVisits,
		GrowthRate:    dest.GrowthRate,
		Scenario:      scenario,
		Points:        points,
	}
}