package main

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"strings"
	"time"
)

//go:embed mockdata/*.json
var mockData embed.FS
var errProviderUnavailable = errors.New("provider unavailable")

type Provider struct {
	Name       string
	File       string
	MinDelay   time.Duration
	MaxDelay   time.Duration
	FailedRate float64
}

func (p Provider) Fetch(ctx context.Context) ([]Flight, error) {

	select {
	case <-time.After(p.MinDelay + rand.N(p.MaxDelay-p.MinDelay+1)):
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	if rand.Float64() < p.FailedRate {
		return nil, errProviderUnavailable
	}
	raw, err := mockData.ReadFile("mockdata/" + p.File)
	if err != nil {
		return nil, err
	}
	return p.Parse(raw)
}

func (p Provider) Parse(raw []byte) ([]Flight, error) {
	switch p.File {
	case "garuda_indonesia_search_response.json":
		return parseGaruda(raw)
	case "airasia_search_response.json":
		return parseAirAsia(raw)
	case "batik_air_search_response.json":
		return parseBatik(raw)
	case "lion_air_search_response.json":
		return parseLion(raw)
	default:
		return nil, fmt.Errorf("no parser configured for provider file %q", p.File)
	}
}

func parseGaruda(raw []byte) ([]Flight, error) {
	var response struct {
		Flights []struct {
			FlightID    string `json:"flight_id"`
			Airline     string `json:"airline"`
			AirlineCode string `json:"airline_code"`
			Departure   struct {
				Airport string `json:"airport"`
				City    string `json:"city"`
				Time    string `json:"time"`
			} `json:"departure"`
			Arrival struct {
				Airport string `json:"airport"`
				City    string `json:"city"`
				Time    string `json:"time"`
			} `json:"arrival"`
			Stops          int      `json:"stops"`
			Aircraft       *string  `json:"aircraft"`
			Price          Price    `json:"price"`
			AvailableSeats int      `json:"available_seats"`
			CabinClass     string   `json:"fare_class"`
			Amenities      []string `json:"amenities"`
			Baggage        struct {
				CarryOn int `json:"carry_on"`
				Checked int `json:"checked"`
			} `json:"baggage"`
		} `json:"flights"`
	}
	if err := json.Unmarshal(raw, &response); err != nil {
		return nil, fmt.Errorf("decode Garuda response: %w", err)
	}

	flights := make([]Flight, 0, len(response.Flights))
	for i, item := range response.Flights {
		departure, err := parseProviderTime(item.Departure.Time, "")
		if err != nil {
			return nil, fmt.Errorf("Garuda flight %d departure time: %w", i, err)
		}
		arrival, err := parseProviderTime(item.Arrival.Time, "")
		if err != nil {
			return nil, fmt.Errorf("Garuda flight %d arrival time: %w", i, err)
		}
		flights = append(flights, Flight{
			Provider:       item.Airline,
			FlightNumber:   item.FlightID,
			Airline:        Airline{Name: item.Airline, Code: item.AirlineCode},
			Departure:      Point{Airport: item.Departure.Airport, City: item.Departure.City, Datetime: departure},
			Arrival:        Point{Airport: item.Arrival.Airport, City: item.Arrival.City, Datetime: arrival},
			Stops:          item.Stops,
			Price:          item.Price,
			AvailableSeats: item.AvailableSeats,
			CabinClass:     item.CabinClass,
			Aircraft:       item.Aircraft,
			Amenities:      item.Amenities,
			Baggage: Baggage{
				CarryOn: fmt.Sprintf("%d piece(s)", item.Baggage.CarryOn),
				Checked: fmt.Sprintf("%d piece(s)", item.Baggage.Checked),
			},
		})
	}
	return flights, nil
}

func parseAirAsia(raw []byte) ([]Flight, error) {
	var response struct {
		Flights []struct {
			FlightCode   string `json:"flight_code"`
			FromAirport  string `json:"from_airport"`
			ToAirport    string `json:"to_airport"`
			DepartTime   string `json:"depart_time"`
			ArriveTime   string `json:"arrive_time"`
			DirectFlight bool   `json:"direct_flight"`
			Stops        []struct {
				Airport string `json:"airport"`
			} `json:"stops"`
			PriceIDR    int64  `json:"price_idr"`
			Seats       int    `json:"seats"`
			CabinClass  string `json:"cabin_class"`
			BaggageNote string `json:"baggage_note"`
		} `json:"flights"`
	}
	if err := json.Unmarshal(raw, &response); err != nil {
		return nil, fmt.Errorf("decode AirAsia response: %w", err)
	}

	flights := make([]Flight, 0, len(response.Flights))
	for i, item := range response.Flights {
		departure, err := parseProviderTime(item.DepartTime, "")
		if err != nil {
			return nil, fmt.Errorf("AirAsia flight %d departure time: %w", i, err)
		}
		arrival, err := parseProviderTime(item.ArriveTime, "")
		if err != nil {
			return nil, fmt.Errorf("AirAsia flight %d arrival time: %w", i, err)
		}
		stops := len(item.Stops)
		if item.DirectFlight {
			stops = 0
		} else if stops == 0 {
			stops = 1
		}
		code := item.FlightCode
		if len(code) > 2 {
			code = code[:2]
		}
		flights = append(flights, Flight{
			Provider:       "AirAsia",
			FlightNumber:   item.FlightCode,
			Airline:        Airline{Name: "AirAsia", Code: code},
			Departure:      Point{Airport: item.FromAirport, Datetime: departure},
			Arrival:        Point{Airport: item.ToAirport, Datetime: arrival},
			Stops:          stops,
			Price:          Price{Amount: item.PriceIDR, Currency: "IDR"},
			AvailableSeats: item.Seats,
			CabinClass:     item.CabinClass,
			Baggage:        Baggage{CarryOn: item.BaggageNote},
			Amenities:      []string{},
		})
	}
	return flights, nil
}

func parseBatik(raw []byte) ([]Flight, error) {
	var response struct {
		Results []struct {
			FlightNumber  string `json:"flightNumber"`
			AirlineName   string `json:"airlineName"`
			AirlineIATA   string `json:"airlineIATA"`
			Origin        string `json:"origin"`
			Destination   string `json:"destination"`
			DepartureTime string `json:"departureDateTime"`
			ArrivalTime   string `json:"arrivalDateTime"`
			Stops         int    `json:"numberOfStops"`
			Fare          struct {
				TotalPrice int64  `json:"totalPrice"`
				Currency   string `json:"currencyCode"`
				Class      string `json:"class"`
			} `json:"fare"`
			Seats           int      `json:"seatsAvailable"`
			Aircraft        *string  `json:"aircraftModel"`
			BaggageInfo     string   `json:"baggageInfo"`
			OnboardServices []string `json:"onboardServices"`
		} `json:"results"`
	}
	if err := json.Unmarshal(raw, &response); err != nil {
		return nil, fmt.Errorf("decode Batik Air response: %w", err)
	}

	flights := make([]Flight, 0, len(response.Results))
	for i, item := range response.Results {
		departure, err := parseProviderTime(item.DepartureTime, "")
		if err != nil {
			return nil, fmt.Errorf("Batik Air flight %d departure time: %w", i, err)
		}
		arrival, err := parseProviderTime(item.ArrivalTime, "")
		if err != nil {
			return nil, fmt.Errorf("Batik Air flight %d arrival time: %w", i, err)
		}
		cabinClass := "economy"
		if !strings.EqualFold(item.Fare.Class, "Y") {
			cabinClass = strings.ToLower(item.Fare.Class)
		}
		carryOn, checked := parseBatikBaggage(item.BaggageInfo)
		flights = append(flights, Flight{
			Provider:       item.AirlineName,
			FlightNumber:   item.FlightNumber,
			Airline:        Airline{Name: item.AirlineName, Code: item.AirlineIATA},
			Departure:      Point{Airport: item.Origin, Datetime: departure},
			Arrival:        Point{Airport: item.Destination, Datetime: arrival},
			Stops:          item.Stops,
			Price:          Price{Amount: item.Fare.TotalPrice, Currency: item.Fare.Currency},
			AvailableSeats: item.Seats,
			CabinClass:     cabinClass,
			Aircraft:       item.Aircraft,
			Baggage:        Baggage{CarryOn: carryOn, Checked: checked},
			Amenities:      item.OnboardServices,
		})
	}
	return flights, nil
}

func parseLion(raw []byte) ([]Flight, error) {
	var response struct {
		Data struct {
			Flights []struct {
				ID      string `json:"id"`
				Carrier struct {
					Name string `json:"name"`
					IATA string `json:"iata"`
				} `json:"carrier"`
				Route struct {
					From struct {
						Code string `json:"code"`
						City string `json:"city"`
					} `json:"from"`
					To struct {
						Code string `json:"code"`
						City string `json:"city"`
					} `json:"to"`
				} `json:"route"`
				Schedule struct {
					Departure         string `json:"departure"`
					DepartureTimezone string `json:"departure_timezone"`
					Arrival           string `json:"arrival"`
					ArrivalTimezone   string `json:"arrival_timezone"`
				} `json:"schedule"`
				FlightTime int  `json:"flight_time"`
				IsDirect   bool `json:"is_direct"`
				StopCount  int  `json:"stop_count"`
				Pricing    struct {
					Total    int64  `json:"total"`
					Currency string `json:"currency"`
					FareType string `json:"fare_type"`
				} `json:"pricing"`
				SeatsLeft int    `json:"seats_left"`
				PlaneType string `json:"plane_type"`
				Services  struct {
					WifiAvailable bool `json:"wifi_available"`
					MealsIncluded bool `json:"meals_included"`
					Baggage       struct {
						Cabin string `json:"cabin"`
						Hold  string `json:"hold"`
					} `json:"baggage_allowance"`
				} `json:"services"`
			} `json:"available_flights"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &response); err != nil {
		return nil, fmt.Errorf("decode Lion Air response: %w", err)
	}

	flights := make([]Flight, 0, len(response.Data.Flights))
	for i, item := range response.Data.Flights {
		departure, err := parseProviderTime(item.Schedule.Departure, item.Schedule.DepartureTimezone)
		if err != nil {
			return nil, fmt.Errorf("Lion Air flight %d departure time: %w", i, err)
		}
		arrival, err := parseProviderTime(item.Schedule.Arrival, item.Schedule.ArrivalTimezone)
		if err != nil {
			return nil, fmt.Errorf("Lion Air flight %d arrival time: %w", i, err)
		}
		stops := item.StopCount
		if item.IsDirect {
			stops = 0
		} else if stops == 0 {
			stops = 1
		}
		amenities := []string{}
		if item.Services.WifiAvailable {
			amenities = append(amenities, "wifi")
		}
		if item.Services.MealsIncluded {
			amenities = append(amenities, "meal")
		}
		flights = append(flights, Flight{
			Provider:       item.Carrier.Name,
			FlightNumber:   item.ID,
			Airline:        Airline{Name: item.Carrier.Name, Code: item.Carrier.IATA},
			Departure:      Point{Airport: item.Route.From.Code, City: item.Route.From.City, Datetime: departure},
			Arrival:        Point{Airport: item.Route.To.Code, City: item.Route.To.City, Datetime: arrival},
			Duration:       Duration{TotalMinutes: item.FlightTime},
			Stops:          stops,
			Price:          Price{Amount: item.Pricing.Total, Currency: item.Pricing.Currency},
			AvailableSeats: item.SeatsLeft,
			CabinClass:     strings.ToLower(item.Pricing.FareType),
			Aircraft:       &item.PlaneType,
			Amenities:      amenities,
			Baggage:        Baggage{CarryOn: item.Services.Baggage.Cabin, Checked: item.Services.Baggage.Hold},
		})
	}
	return flights, nil
}

func parseProviderTime(value, location string) (time.Time, error) {
	if location != "" {
		loc, err := time.LoadLocation(location)
		if err != nil {
			return time.Time{}, fmt.Errorf("load timezone %q: %w", location, err)
		}
		parsed, err := time.ParseInLocation("2006-01-02T15:04:05", value, loc)
		if err != nil {
			return time.Time{}, err
		}
		return parsed, nil
	}

	for _, layout := range []string{time.RFC3339Nano, "2006-01-02T15:04:05-0700"} {
		parsed, err := time.Parse(layout, value)
		if err == nil {
			return parsed, nil
		}
	}
	return time.Time{}, fmt.Errorf("unsupported datetime %q", value)
}

func parseBatikBaggage(value string) (carryOn, checked string) {
	for _, item := range strings.Split(value, ",") {
		item = strings.TrimSpace(item)
		switch {
		case strings.Contains(strings.ToLower(item), "cabin"):
			carryOn = strings.TrimSpace(strings.TrimSuffix(item, "cabin"))
		case strings.Contains(strings.ToLower(item), "checked"):
			checked = strings.TrimSpace(strings.TrimSuffix(item, "checked"))
		}
	}
	return carryOn, checked
}
