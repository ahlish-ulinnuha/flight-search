# flight-search

## Requirements
- Go 1.23 or newer

## Run 
```bash
go run .          #starts on localhost:9099
```

## API
 
### `POST /search`
Request body (unknown fields are rejected, max 64 KB):
 
```json
{
  "origin": "CGK",
  "destination": "DPS",
  "departureDate": "2025-12-15",
  "passengers": 1,
  "cabinClass": "economy",
  "sortBy": "best_value",
  "filters": {
    "minPrice": 0,
    "maxPrice": 2000000,
    "maxStops": 1,
    "airlines": ["Garuda Indonesia", "JT"],
    "maxDurationMinutes": 180,
    "departureTimeFrom": "06:00",
    "departureTimeTo": "12:00",
    "arrivalTimeFrom": "",
    "arrivalTimeTo": ""
  }
}
```

Example
```bash 
curl --location --request POST 'localhost:9099/search' \
--header 'Content-Type: application/json' \
--data-raw '{
  "origin": "CGK",
  "destination": "DPS",
  "departureDate": "2025-12-15",
  "passengers": 1,
  "cabinClass": "economy",
  "sortBy": "best_value",
  "filters": {
    "minPrice": 0,
    "maxPrice": 2000000,
    "maxStops": 1,
    "airlines": ["Garuda Indonesia", "JT"],
    "maxDurationMinutes": 180,
    "departureTimeFrom": "06:00",
    "departureTimeTo": "12:00",
    "arrivalTimeFrom": "",
    "arrivalTimeTo": ""
  }
}'
```

| Field | Required | Default | Notes |
|---|---|---|---|
| `origin`, `destination` | yes | | IATA codes, unique |
| `departureDate` | yes | | `YYYY-MM-DD` |
| `returnDate` | no | | still not supported yet |
| `passengers` | no | `1` | optional |
| `cabinClass` | no | `economy` | optional |
| `sortBy` | no | `best_value` | `best_value`, `price_asc`, `price_desc`, `duration_asc`, `duration_desc`, `departure_time`, `arrival_time` |
| `filters` | no | | optional |

Response
```json
{
    "search_criteria": {
        "origin": "CGK",
        "destination": "DPS",
        "departure_date": "2025-12-15",
        "passengers": 1,
        "cabin_class": "economy"
    },
    "metadata": {
        "total_results": 3,
        "providers_queried": 4,
        "providers_succeeded": 4,
        "providers_failed": 0,
        "search_time_ms": 2.526917,
        "cache_hit": false
    },
    "flights": [
        {
            "id": "JT742_LionAir",
            "provider": "Lion Air",
            "airline": {
                "name": "Lion Air",
                "code": "JT"
            },
            "flight_number": "JT742",
            "departure": {
                "airport": "CGK",
                "city": "Jakarta",
                "datetime": "2025-12-15T11:45:00+07:00",
                "timestamp": 1765773900
            },
            "arrival": {
                "airport": "DPS",
                "city": "Denpasar",
                "datetime": "2025-12-15T14:35:00+08:00",
                "timestamp": 1765780500
            },
            "duration": {
                "total_minutes": 110,
                "formatted": "1h 50m"
            },
            "stops": 0,
            "price": {
                "amount": 890000,
                "currency": "IDR",
                "formatted": "Rp890.000"
            },
            "available_seats": 38,
            "cabin_class": "economy",
            "aircraft": "Boeing 737-800",
            "amenities": [],
            "baggage": {
                "carry_on": "7 kg",
                "checked": "20 kg"
            },
            "best_value_score": 100
        },
        {
            "id": "GA400_GarudaIndonesia",
            "provider": "Garuda Indonesia",
            "airline": {
                "name": "Garuda Indonesia",
                "code": "GA"
            },
            "flight_number": "GA400",
            "departure": {
                "airport": "CGK",
                "city": "Jakarta",
                "datetime": "2025-12-15T06:00:00+07:00",
                "timestamp": 1765753200
            },
            "arrival": {
                "airport": "DPS",
                "city": "Denpasar",
                "datetime": "2025-12-15T08:50:00+08:00",
                "timestamp": 1765759800
            },
            "duration": {
                "total_minutes": 110,
                "formatted": "1h 50m"
            },
            "stops": 0,
            "price": {
                "amount": 1250000,
                "currency": "IDR",
                "formatted": "Rp1.250.000"
            },
            "available_seats": 28,
            "cabin_class": "economy",
            "aircraft": "Boeing 737-800",
            "amenities": [
                "wifi",
                "meal",
                "entertainment"
            ],
            "baggage": {
                "carry_on": "1 piece(s)",
                "checked": "2 piece(s)"
            },
            "best_value_score": 79.8
        },
        {
            "id": "GA410_GarudaIndonesia",
            "provider": "Garuda Indonesia",
            "airline": {
                "name": "Garuda Indonesia",
                "code": "GA"
            },
            "flight_number": "GA410",
            "departure": {
                "airport": "CGK",
                "city": "Jakarta",
                "datetime": "2025-12-15T09:30:00+07:00",
                "timestamp": 1765765800
            },
            "arrival": {
                "airport": "DPS",
                "city": "Denpasar",
                "datetime": "2025-12-15T12:25:00+08:00",
                "timestamp": 1765772700
            },
            "duration": {
                "total_minutes": 115,
                "formatted": "1h 55m"
            },
            "stops": 0,
            "price": {
                "amount": 1450000,
                "currency": "IDR",
                "formatted": "Rp1.450.000"
            },
            "available_seats": 15,
            "cabin_class": "economy",
            "aircraft": "Airbus A330-300",
            "amenities": [
                "wifi",
                "power_outlet",
                "meal",
                "entertainment"
            ],
            "baggage": {
                "carry_on": "1 piece(s)",
                "checked": "2 piece(s)"
            },
            "best_value_score": 71.7
        }
    ]
}
```

| StatusCode | Description |
|---|---|
| `200` | Success |
| `400` | Invalid Request  |
| `429` | Error rate limit |
| `503` | Providers not configured |


## Files
`main.go` 
- Run HTTP server on port 9099
- Provide endpoint POST `/search`
- Validate request, get the data, flight filtering, calculcate best score and build the response
- Limit the request 10 request per second

`search.go`
- Define the searching request, filter and sorting: best_value, price_asc, price_desc, duration_asc, duration_desc, departure_time, dan arrival_time

`provider.go`
- Read mock response from `mockdata/` folder
- Build the JSON data from all airlines into single flight schema

`model.go`
- Define model data such as  Flight, Airline, Point, Price, Duration, dan Baggage
- Validate flight data

`aggregator.go`
- Get data from provider
- Handling retry and timeout
- Build valid flight data

`cache.go`
- Store search results into a cache to avoid redundant request
- Get search result data from cache


`rate_limit.go`
- Rate limit validation for each client IP Address

`mockdata/`
- Sample responses for Garuda Indonesia, AirAsia, Batik Air and Lion Air


## Approach and Design Choices
- Using http.ServerMux for simple routing system so there are no external dependency
- Using standarized Flight model since each airlance return different JSON reponse, so each has its own parser that maps it to the same model, duration is recalculated from timezone-aware departure and arrival times, and invalid flights are skipped
- For backoff failed providers: providers limit by 1 second timeout and 3 times call maximum  with backoff, so if there is failed provider still return the success provider with show the failed providers into metadata
- Duplicate flight will be merge
- All flights will be store in cache so routing and filtering still executed every request
- Best Value filter : 70% for price, 30% duration
- Rate limiter: 10 request per second


## Need improvement
- Round trip search
- Direct flight still not supported
- Batik Air cabin class "Y" still not convert
- Adding unit test
- Gracefull shutdown