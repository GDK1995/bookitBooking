package services

import (
	"bookitBooking/entities"
	"bookitBooking/repositories"
	"fmt"
)

type BookingService interface {
	AddBookingS(booking entities.Booking) error
	DeleteBookingS(bookingID int) error
	DeleteBookingByHotelIDS(hotelID int) error
	UpdateBookingS(updBooking entities.Booking) error
	GetAllBookingS() ([]entities.Booking, error)
	GetBookingByUserS(userID int) ([]entities.Booking, error)
	GetBookingByHotelS(hotelID int) ([]entities.Booking, error)
}

type bookingService struct {
	bookingRepository repositories.BookingRepository
}

func NewBookingService(bookingRepository repositories.BookingRepository) BookingService {
	return &bookingService{bookingRepository: bookingRepository}
}

func (bookingService *bookingService) AddBookingS(booking entities.Booking) error {
	fmt.Println("b", booking)
	err := bookingService.bookingRepository.AddBooking(booking)
	if err != nil {
		return err
	}

	return nil
}

func (bookingService *bookingService) DeleteBookingS(bookingID int) error {
	err := bookingService.bookingRepository.DeleteBooking(bookingID)
	if err != nil {
		return err
	}

	return nil
}

func (bookingService *bookingService) DeleteBookingByHotelIDS(hotelID int) error {
	err := bookingService.bookingRepository.DeleteBookingByHotelID(hotelID)
	if err != nil {
		return err
	}

	return nil
}

func (bookingService *bookingService) UpdateBookingS(updBooking entities.Booking) error {
	booking, err := bookingService.bookingRepository.GetBookingByID(updBooking.ID)
	if err != nil {
		return err
	}

	if updBooking.CancelReason != "" && updBooking.CancelReason != booking.CancelReason {
		booking.CancelReason = updBooking.CancelReason
	}
	if updBooking.Status != "" && updBooking.Status != booking.Status {
		booking.Status = updBooking.Status
	}

	errTwo := bookingService.bookingRepository.UpdateBooking(booking)
	if errTwo != nil {
		return errTwo
	}

	return nil
}

func (bookingService *bookingService) GetAllBookingS() ([]entities.Booking, error) {
	bookings, err := bookingService.bookingRepository.GetAllBooking()
	if err != nil {
		return nil, err
	}

	return bookings, nil
}

func (bookingService *bookingService) GetBookingByUserS(userID int) ([]entities.Booking, error) {
	bookings, err := bookingService.bookingRepository.GetBookingByUser(userID)
	if err != nil {
		return nil, err
	}

	return bookings, nil
}

func (bookingService *bookingService) GetBookingByHotelS(hotelID int) ([]entities.Booking, error) {
	bookings, err := bookingService.bookingRepository.GetBookingByHotel(hotelID)
	if err != nil {
		return nil, err
	}

	return bookings, nil
}
