package main

import (
	"encoding/json"
	"errors"
	"log"
	"math"
	"net/http"
	"slices"
	"strings"
	"time"
)

type Server struct {
	providers []Provider
	cache     *Cache
}

type SearchCriteria struct {
	Origin        string `json:"origin"`
	Destination   string `json:"destination"`
	DepartureDate string `json:"departure_date"`
	Passengers    int    `json:"passengers"`
	CabinClass    string `json:"cabin_class"`
}

type Metadata struct {
	TotalResults       int     `json:"total_results"`
	ProvidersQueried   int     `json:"providers_queried"`
	ProvidersSucceeded int     `json:"providers_succeeded"`
	ProvidersFailed    int     `json:"providers_failed"`
	SearchTimeMs       float64 `json:"search_time_ms"`
	CacheHit           bool    `json:"cache_hit"`
}

type SearchResponse struct {
	SearchCriteria SearchCriteria `json:"search_criteria"`
	Metadata       Metadata       `json:"metadata"`
	Flights        []Flight       `json:"flights"`
}

func main() {
	providers := []Provider{
		{Name: "Garuda Indonesia", File: "garuda_indonesia_search_response.json"},
		{Name: "AirAsia", File: "airasia_search_response.json"},
		{Name: "Batik Air", File: "batik_air_search_response.json"},
		{Name: "Lion Air", File: "lion_air_search_response.json"},
	}
	s := &Server{
		providers: providers,
		cache:     &Cache{duration: time.Minute},
	}

	mux := http.NewServeMux()
	limiter := newRateLimiter(10, time.Second)
	mux.Handle("POST /search", limiter.middleware(http.HandlerFunc(s.handleSearch)))

	server := &http.Server{Addr: ":9099", Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	log.Println("listening on :9099")
	log.Fatal(server.ListenAndServe())
}

func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	var req SearchRequest
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON: " + err.Error()})
		return
	}
	if err := checkRequest(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	log.Printf("search request: %+v", req)

	if len(s.providers) == 0 {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "no providers configured"})
		return
	}

	meta := Metadata{ProvidersQueried: len(s.providers)}
	flights, hit := s.cache.Get()
	if !hit {
		var failed []string
		flights, failed = fetchAll(r.Context(), s.providers)
		meta.ProvidersFailed = len(failed)
		log.Printf("search result: %d flights, failed providers: %v", len(flights), failed)
		if len(failed) > 0 && len(failed) == len(s.providers) {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "all providers failed"})
			return
		}
		flights = comparePrices(flights)
		if len(failed) == 0 {
			s.cache.Set(flights)
		}
	}

	result := filterFlights(flights, req)
	scoreBestValue(result)
	slices.SortFunc(result, func(a, b Flight) int { return strings.Compare(a.ID, b.ID) })
	slices.SortStableFunc(result, sorters[req.SortBy])

	meta.CacheHit = hit
	meta.TotalResults = len(result)
	meta.ProvidersSucceeded = meta.ProvidersQueried - meta.ProvidersFailed
	meta.SearchTimeMs = float64(time.Since(start)) / float64(time.Millisecond)

	writeJSON(w, http.StatusOK, SearchResponse{
		SearchCriteria: SearchCriteria{req.Origin, req.Destination, req.DepartureDate, req.Passengers, req.CabinClass},
		Metadata:       meta,
		Flights:        result,
	})
}
func scoreBestValue(flights []Flight) {
	var cheapest int64
	var fastest int
	hasValidFlight := false
	for _, f := range flights {
		if f.Price.Amount <= 0 || f.Duration.TotalMinutes <= 0 {
			continue
		}
		if !hasValidFlight {
			cheapest, fastest = f.Price.Amount, f.Duration.TotalMinutes
			hasValidFlight = true
			continue
		}
		cheapest = min(cheapest, f.Price.Amount)
		fastest = min(fastest, f.Duration.TotalMinutes)
	}
	if !hasValidFlight {
		return
	}
	for i := range flights {
		if flights[i].Price.Amount <= 0 || flights[i].Duration.TotalMinutes <= 0 {
			flights[i].BestValueScore = 0
			continue
		}
		score := 70*float64(cheapest)/float64(flights[i].Price.Amount) +
			30*float64(fastest)/float64(flights[i].Duration.TotalMinutes)
		flights[i].BestValueScore = math.Round(score*10) / 10
	}
}

func filterFlights(flights []Flight, req SearchRequest) []Flight {
	result := []Flight{}
	for _, f := range flights {
		if checkFlight(f, req) {
			result = append(result, f)
		}
	}
	return result
}

func checkFlight(f Flight, req SearchRequest) bool {
	filter := req.Filters
	switch {
	case f.Departure.Airport != req.Origin || f.Arrival.Airport != req.Destination:
		return false
	case f.Departure.Datetime.Format(time.DateOnly) != req.DepartureDate:
		return false
	case !strings.EqualFold(f.CabinClass, req.CabinClass) || f.AvailableSeats < req.Passengers:
		return false
	case f.Price.Amount < filter.MinPrice || (filter.MaxPrice > 0 && f.Price.Amount > filter.MaxPrice):
		return false
	case filter.MaxStops > 0 && f.Stops > filter.MaxStops:
		return false
	case filter.MaxDurationMinutes > 0 && f.Duration.TotalMinutes > filter.MaxDurationMinutes:
		return false
	case len(filter.Airlines) > 0 && !slices.ContainsFunc(filter.Airlines, func(a string) bool {
		return strings.EqualFold(a, f.Airline.Name) || strings.EqualFold(a, f.Airline.Code)
	}):
		return false
	}
	return inTimeRange(f.Departure.Datetime, filter.DepartureFrom, filter.DepartureTo) &&
		inTimeRange(f.Arrival.Datetime, filter.ArrivalFrom, filter.ArrivalTo)
}

func inTimeRange(time time.Time, from, to string) bool {
	clock := time.Format("15:04")
	return (from == "" || clock >= from) && (to == "" || clock <= to)
}

func comparePrices(flights []Flight) []Flight {
	sorted := slices.Clone(flights)
	slices.SortStableFunc(sorted, sorters["price_asc"])

	seen := map[string]int{}
	result := []Flight{}
	for _, f := range sorted {
		key := f.FlightNumber + "|" + f.Departure.Airport + "|" + f.Arrival.Airport + "|" +
			f.Departure.Datetime.UTC().Format(time.RFC3339) + "|" + f.CabinClass
		if i, ok := seen[key]; ok {
			result[i].OtherOffers = append(result[i].OtherOffers, Offer{f.Provider, f.Price})
			continue
		}
		seen[key] = len(result)
		result = append(result, f)
	}
	return result
}

func checkRequest(searchRequest *SearchRequest) error {
	searchRequest.Origin = strings.ToUpper(searchRequest.Origin)
	searchRequest.Destination = strings.ToUpper(searchRequest.Destination)
	if searchRequest.CabinClass == "" {
		searchRequest.CabinClass = "economy"
	}
	if searchRequest.Passengers == 0 {
		searchRequest.Passengers = 1
	}
	if searchRequest.SortBy == "" {
		searchRequest.SortBy = "best_value"
	}

	if searchRequest.Origin == "" || searchRequest.Destination == "" || searchRequest.Origin == searchRequest.Destination {
		return errors.New("asal dan tujuan wajib diisi dan harus berbeda")
	}
	if _, err := time.Parse(time.DateOnly, searchRequest.DepartureDate); err != nil {
		return errors.New("tanggal keberangkatan harus dalam format YYYY-MM-DD")
	}
	if searchRequest.ReturnDate != nil {
		return errors.New("rute belum tersedia untuk perjalanan pulang pergi")
	}
	if searchRequest.Passengers < 0 {
		return errors.New("jumlah penumpang harus diisi dan lebih besar dari 0")
	}
	if _, ok := sorters[searchRequest.SortBy]; !ok {
		return errors.New("opsi pengurutan (sortby) tidak valid. Pilih salah satu dari: best_value, price_asc, price_desc, duration_asc, duration_desc, departure_time, atau arrival_time")
	}
	f := searchRequest.Filters
	for _, v := range []string{f.DepartureFrom, f.DepartureTo, f.ArrivalFrom, f.ArrivalTo} {
		if _, err := time.Parse("15:04", v); v != "" && (err != nil || len(v) != 5) {
			return errors.New("filter waktu harus dalam format HH:MM")
		}
	}
	return nil
}

func writeJSON(w http.ResponseWriter, i int, response any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(i)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("write response: %v", err)
	}
}
