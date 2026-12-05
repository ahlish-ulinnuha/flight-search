package main

import (
	"log"
	"sync"
	"time"
)

type Cache struct {
	mutex    sync.Mutex
	duration time.Duration
	flights  []Flight
	expires  time.Time
}

func (c *Cache) Set(flights []Flight) {
	log.Printf("cache set: %d flights", len(flights))
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.flights = flights
	c.expires = time.Now().Add(c.duration)
}

func (c *Cache) Get() ([]Flight, bool) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if time.Now().After(c.expires) {
		return nil, false
	}
	return c.flights, true
}
