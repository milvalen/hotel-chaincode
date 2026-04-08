package fabric

import (
	"encoding/json"
	"errors"
	"hotel-chaincode/internal/domain"

	"github.com/google/uuid"
	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

type BookingRepository struct {
	ctx contractapi.TransactionContextInterface
}

func NewBookingRepository(ctx contractapi.TransactionContextInterface) domain.BookingRepository {
	return &BookingRepository{ctx: ctx}
}

func (r *BookingRepository) Exists(id uuid.UUID) (bool, error) {
	data, err := r.ctx.GetStub().GetState(id.String())
	if err != nil {
		return false, err
	}

	return data != nil, nil
}

func (r *BookingRepository) Get(id uuid.UUID) (*domain.Booking, error) {
	data, err := r.ctx.GetStub().GetState(id.String())
	if err != nil || data == nil {
		return nil, errors.New("booking not found")
	}

	var booking domain.Booking

	err = json.Unmarshal(data, &booking)
	if err != nil {
		return nil, err
	}

	return &booking, nil
}

func (r *BookingRepository) Save(booking *domain.Booking) error {
	data, err := json.Marshal(booking)
	if err != nil {
		return err
	}

	err = r.ctx.GetStub().PutState(booking.ID.String(), data)
	if err != nil {
		return err
	}

	return nil
}
