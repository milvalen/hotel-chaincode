package domain

import "github.com/google/uuid"

type BookingRepository interface {
	Exists(id uuid.UUID) (bool, error)
	Save(booking *Booking) error
	Get(id uuid.UUID) (*Booking, error)
}
