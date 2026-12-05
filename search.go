package main

import "cmp"

type SearchRequest struct {
	Origin        string  `json:"origin"`
	Destination   string  `json:"destination"`
	DepartureDate string  `json:"departureDate"`
	ReturnDate    *string `json:"returnDate"`
	Passengers    int     `json:"passengers"`
	CabinClass    string  `json:"cabinClass"`
	SortBy        string  `json:"sortBy"`
	Filters       Filters `json:"filters"`
}

type Filters struct {
	MinPrice           int64    `json:"minPrice"`
	MaxPrice           int64    `json:"maxPrice"`
	MaxStops           int      `json:"maxStops"`
	Airlines           []string `json:"airlines"`
	MaxDurationMinutes int      `json:"maxDurationMinutes"`
	DepartureFrom      string   `json:"departureTimeFrom"`
	DepartureTo        string   `json:"departureTimeTo"`
	ArrivalFrom        string   `json:"arrivalTimeFrom"`
	ArrivalTo          string   `json:"arrivalTimeTo"`
}

var sorters = map[string]func(a, b Flight) int{
	"best_value":     descending(func(f Flight) float64 { return f.BestValueScore }),
	"price_asc":      ascending(func(f Flight) int64 { return f.Price.Amount }),
	"price_desc":     descending(func(f Flight) int64 { return f.Price.Amount }),
	"duration_asc":   ascending(func(f Flight) int { return f.Duration.TotalMinutes }),
	"duration_desc":  descending(func(f Flight) int { return f.Duration.TotalMinutes }),
	"departure_time": ascending(func(f Flight) int64 { return f.Departure.Timestamp }),
	"arrival_time":   ascending(func(f Flight) int64 { return f.Arrival.Timestamp }),
}

func ascending[T cmp.Ordered](key func(Flight) T) func(a, b Flight) int {
	return func(a, b Flight) int {
		return cmp.Compare(key(a), key(b))
	}
}

func descending[T cmp.Ordered](key func(Flight) T) func(a, b Flight) int {
	return func(a, b Flight) int {
		return cmp.Compare(key(b), key(a))
	}
}
