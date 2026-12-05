package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

type Flight struct {
	ID             string   `json:"id"`
	Provider       string   `json:"provider"`
	Airline        Airline  `json:"airline"`
	FlightNumber   string   `json:"flight_number"`
	Departure      Point    `json:"departure"`
	Arrival        Point    `json:"arrival"`
	Duration       Duration `json:"duration"`
	Stops          int      `json:"stops"`
	Price          Price    `json:"price"`
	AvailableSeats int      `json:"available_seats"`
	CabinClass     string   `json:"cabin_class"`
	Aircraft       *string  `json:"aircraft"`
	Amenities      []string `json:"amenities"`
	Baggage        Baggage  `json:"baggage"`
	BestValueScore float64  `json:"best_value_score"`
	OtherOffers    []Offer  `json:"other_offers,omitempty"`
}

var cities = map[string]string{"CGK": "Jakarta", "DPS": "Denpasar", "SUB": "Surabaya"}

func (f Flight) validate() error {
	switch {
	case f.FlightNumber == "" || f.Departure.Airport == "" || f.Arrival.Airport == "":
		return errors.New("flight number atau airport belum diisi")
	case f.Departure.Datetime.IsZero() || f.Arrival.Datetime.IsZero():
		return errors.New("waktu keberangkatan atau kedatangan belum diisi")
	case !f.Arrival.Datetime.After(f.Departure.Datetime):
		return errors.New("kedatangan tidak setelah keberangkatan")
	case f.Duration.TotalMinutes <= 0:
		return errors.New("duration tidak valid")
	case f.Price.Amount <= 0 || f.Price.Currency != "IDR":
		return errors.New("harga tidak valid")
	}
	return nil
}

func (f *Flight) complete() {
	f.ID = f.FlightNumber + "_" + strings.ReplaceAll(f.Provider, " ", "")
	for _, p := range []*Point{&f.Departure, &f.Arrival} {
		p.City = cities[p.Airport]
		p.Timestamp = p.Datetime.Unix()
	}

	minutes := int(f.Arrival.Datetime.Sub(f.Departure.Datetime).Minutes())
	f.Duration = Duration{minutes, fmt.Sprintf("%dh %dm", minutes/60, minutes%60)}
	f.Price.Formatted = formatIDR(f.Price.Amount)
	if f.Amenities == nil {
		f.Amenities = []string{}
	}
}

type Airline struct {
	Name string `json:"name"`
	Code string `json:"code"`
}

type Point struct {
	Airport   string    `json:"airport"`
	City      string    `json:"city"`
	Datetime  time.Time `json:"datetime"`
	Timestamp int64     `json:"timestamp"`
}

type Duration struct {
	TotalMinutes int    `json:"total_minutes"`
	Formatted    string `json:"formatted"`
}

type Price struct {
	Amount    int64  `json:"amount"`
	Currency  string `json:"currency"`
	Formatted string `json:"formatted"`
}

type Baggage struct {
	CarryOn string `json:"carry_on"`
	Checked string `json:"checked"`
}

type Offer struct {
	Provider string `json:"provider"`
	Price    Price  `json:"price"`
}

func formatIDR(amount int64) string {
	s := strconv.FormatInt(amount, 10)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "." + s[i:]
	}
	return "Rp" + s
}
