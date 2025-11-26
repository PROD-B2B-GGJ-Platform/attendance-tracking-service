package service

import (
	"context"
	"fmt"
	"time"

	"github.com/PROD-B2B-GGJ-Platform/attendance-tracking-service/internal/config"
)

type AttendanceEvent struct {
	EmployeeID  string    `json:"employeeId"`
	EventType   string    `json:"eventType"` // checkin, checkout
	Timestamp   time.Time `json:"timestamp"`
	Location    Location  `json:"location"`
	DeviceID    string    `json:"deviceId"`
}

type Location struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type AttendanceRecord struct {
	ID          string    `json:"id"`
	EmployeeID  string    `json:"employeeId"`
	CheckInTime time.Time `json:"checkInTime"`
	CheckOutTime *time.Time `json:"checkOutTime,omitempty"`
	Duration    int64     `json:"duration"` // seconds
	Location    Location  `json:"location"`
}

type AttendanceService struct {
	config      *config.Config
	eventBuffer chan AttendanceEvent
}

func NewAttendanceService(cfg *config.Config) *AttendanceService {
	return &AttendanceService{
		config:      cfg,
		eventBuffer: make(chan AttendanceEvent, cfg.BufferSize),
	}
}

func (s *AttendanceService) CheckIn(ctx context.Context, event AttendanceEvent) error {
	event.EventType = "checkin"
	event.Timestamp = time.Now()

	// Validate geolocation
	if err := s.validateLocation(event.Location); err != nil {
		return fmt.Errorf("invalid location: %w", err)
	}

	// Write to buffer (fast, non-blocking)
	select {
	case s.eventBuffer <- event:
		// TODO: Update Redis cache
		return nil
	default:
		return fmt.Errorf("buffer full, try again")
	}
}

func (s *AttendanceService) CheckOut(ctx context.Context, event AttendanceEvent) error {
	event.EventType = "checkout"
	event.Timestamp = time.Now()

	select {
	case s.eventBuffer <- event:
		return nil
	default:
		return fmt.Errorf("buffer full, try again")
	}
}

func (s *AttendanceService) GetEmployeeAttendance(ctx context.Context, employeeID string, from, to time.Time) ([]AttendanceRecord, error) {
	// TODO: Query from database with date range
	return []AttendanceRecord{}, nil
}

func (s *AttendanceService) GetAttendanceReport(ctx context.Context, from, to time.Time) (map[string]interface{}, error) {
	// TODO: Generate report
	return map[string]interface{}{
		"totalEmployees": 0,
		"presentToday":   0,
		"absentToday":    0,
		"lateToday":      0,
	}, nil
}

func (s *AttendanceService) StartBatchProcessor(ctx context.Context) {
	batch := make([]AttendanceEvent, 0, s.config.BatchSize)
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case event := <-s.eventBuffer:
			batch = append(batch, event)
			
			if len(batch) >= s.config.BatchSize {
				s.processBatch(batch)
				batch = make([]AttendanceEvent, 0, s.config.BatchSize)
			}
		case <-ticker.C:
			if len(batch) > 0 {
				s.processBatch(batch)
				batch = make([]AttendanceEvent, 0, s.config.BatchSize)
			}
		}
	}
}

func (s *AttendanceService) processBatch(batch []AttendanceEvent) {
	// TODO: Bulk insert to PostgreSQL
	fmt.Printf("Processing batch of %d events\n", len(batch))
}

func (s *AttendanceService) validateLocation(loc Location) error {
	// TODO: Validate employee is within allowed geofence
	if loc.Latitude < -90 || loc.Latitude > 90 {
		return fmt.Errorf("invalid latitude")
	}
	if loc.Longitude < -180 || loc.Longitude > 180 {
		return fmt.Errorf("invalid longitude")
	}
	return nil
}

