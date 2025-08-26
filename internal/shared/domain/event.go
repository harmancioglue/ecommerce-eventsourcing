package domain

import (
	"encoding/json"
	"github.com/google/uuid"
	"time"
)

type EventType string
type EventID string
type AggregateID string

type Event interface {
	GetEventID() EventID
	GetAggregateID() AggregateID
	GetEventType() EventType
	GetData() []byte
	GetTimestamp() time.Time
	GetVersion() int
}

type BaseEvent struct {
	EventID     EventID     `json:"event_id"`
	AggregateID AggregateID `json:"aggregate_id"`
	EventType   EventType   `json:"event_type"`
	Data        []byte      `json:"data"`
	Timestamp   time.Time   `json:"timestamp"`
	Version     int         `json:"version"`
}

func (e *BaseEvent) GetEventID() EventID         { return e.EventID }
func (e *BaseEvent) GetAggregateID() AggregateID { return e.AggregateID }
func (e *BaseEvent) GetEventType() EventType     { return e.EventType }
func (e *BaseEvent) GetData() []byte             { return e.Data }
func (e *BaseEvent) GetTimestamp() time.Time     { return e.Timestamp }
func (e *BaseEvent) GetVersion() int             { return e.Version }

func NewBaseEvent(aggregateID AggregateID, eventType EventType, data interface{}) (*BaseEvent, error) {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}

	return &BaseEvent{
		EventID:     EventID(uuid.New().String()),
		AggregateID: aggregateID,
		EventType:   eventType,
		Data:        jsonData,
		Timestamp:   time.Now().UTC(),
		Version:     1,
	}, nil
}
