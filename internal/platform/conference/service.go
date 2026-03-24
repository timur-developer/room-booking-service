package conference

import (
	"context"
	"fmt"
)

type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) CreateConferenceLink(_ context.Context, bookingID string) (string, error) {
	return fmt.Sprintf("https://conference.local/bookings/%s", bookingID), nil
}
