package usecase

import (
	"errors"
	"hotel-chaincode/internal/domain"
	"time"

	"github.com/google/uuid"
)

type BookingUsecase struct {
	repo domain.BookingRepository
}

func NewBookingUsecase(repo domain.BookingRepository) BookingUsecase {
	return BookingUsecase{repo: repo}
}

func (u *BookingUsecase) CreateBooking(id, roomID, guestID, checkInDate, checkOutDate string) error {
	checkIn, err := time.Parse(time.RFC3339, checkInDate)
	if err != nil {
		return err
	}
	checkOut, err := time.Parse(time.RFC3339, checkOutDate)
	if err != nil {
		return err
	}

	exists, err := u.repo.Exists(uuid.MustParse(id))
	if err != nil {
		return err
	}
	if exists {
		return errors.New("booking already exists")
	}

	booking := &domain.Booking{
		ID:           uuid.MustParse(id),
		RoomID:       uuid.MustParse(roomID),
		GuestID:      uuid.MustParse(guestID),
		Status:       domain.BookingStatusCreated,
		CreatedAt:    time.Now().UTC(),
		CheckInDate:  checkIn,
		CheckOutDate: checkOut,
	}

	return u.repo.Save(booking)
}

func (u *BookingUsecase) GetBooking(id string) (*domain.Booking, error) {
	return u.repo.Get(uuid.MustParse(id))
}

func (u *BookingUsecase) ConfirmBooking(id string) error {
	booking, err := u.repo.Get(uuid.MustParse(id))
	if err != nil {
		return err
	}
	if booking.Status != domain.BookingStatusCreated {
		return errors.New("booking is not in created status")
	}

	booking.Status = domain.BookingStatusConfirmed

	return u.repo.Save(booking)
}

func (u *BookingUsecase) CancelBooking(id string) error {
	booking, err := u.repo.Get(uuid.MustParse(id))
	if err != nil {
		return err
	}
	if booking.Status != domain.BookingStatusCreated {
		return errors.New("booking is not in created status")
	}

	booking.Status = domain.BookingStatusCancelled

	return u.repo.Save(booking)
}
