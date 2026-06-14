package events

import (
	"sync"
	"time"
)

// Event represents a domain event contract.
type Event interface {
	GetName() string
	GetDateTime() time.Time
	GetPayload() interface{}
	SetPayload(payload interface{})
}

// EventHandler represents a listener for a domain event.
type EventHandler interface {
	Handle(event Event, wg *sync.WaitGroup)
}

// EventDispatcher manages registering and dispatching events.
type EventDispatcher interface {
	Register(eventName string, handler EventHandler) error
	Dispatch(event Event) error
	Remove(eventName string, handler EventHandler) error
	Has(eventName string, handler EventHandler) bool
	Clear() error
}
