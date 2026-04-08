package fabric

import (
	"github.com/hyperledger/fabric-contract-api-go/contractapi"

	"hotel-chaincode/internal/domain"
	"hotel-chaincode/internal/repository/fabric"
	"hotel-chaincode/internal/usecase"
)

type BookingContract struct {
	contractapi.Contract
}

func (c *BookingContract) CreateBooking(ctx contractapi.TransactionContextInterface, id, roomID, guestID, checkInDate, checkOutDate string) error {
	repo := fabric.NewBookingRepository(ctx)
	usecase := usecase.NewBookingUsecase(repo)

	return usecase.CreateBooking(id, roomID, guestID, checkInDate, checkOutDate)
}

func (c *BookingContract) GetBooking(ctx contractapi.TransactionContextInterface, id string) (*domain.Booking, error) {
	repo := fabric.NewBookingRepository(ctx)
	usecase := usecase.NewBookingUsecase(repo)

	return usecase.GetBooking(id)
}

func (c *BookingContract) ConfirmBooking(ctx contractapi.TransactionContextInterface, id string) error {
	repo := fabric.NewBookingRepository(ctx)
	usecase := usecase.NewBookingUsecase(repo)

	return usecase.ConfirmBooking(id)
}

func (c *BookingContract) CancelBooking(ctx contractapi.TransactionContextInterface, id string) error {
	repo := fabric.NewBookingRepository(ctx)
	usecase := usecase.NewBookingUsecase(repo)

	return usecase.CancelBooking(id)
}
