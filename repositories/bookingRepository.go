package repositories

import (
	"bookitBooking/entities"

	"gorm.io/gorm"
)

type BookingRepository interface {
	AddBooking(booking entities.Booking) error
	DeleteBooking(bookingID int) error
	DeleteBookingByHotelID(hotelID int) error
	UpdateBooking(updBooking entities.Booking) error
	GetAllBooking() ([]entities.Booking, error)
	GetBookingByID(bookingID int) (entities.Booking, error)
	GetBookingByUser(userID int) ([]entities.Booking, error)
	GetBookingByHotel(hotelID int) ([]entities.Booking, error)
}

type bookingRepository struct {
	gormDB *gorm.DB
}

func NewBookingRepository(gormDB *gorm.DB) BookingRepository {
	return &bookingRepository{gormDB: gormDB}
}

func (bookingRepository *bookingRepository) AddBooking(booking entities.Booking) error {
	err := bookingRepository.gormDB.Create(&booking).Error
	if err != nil {
		return err
	}

	return nil
}

func (bookingRepository *bookingRepository) GetBookingByID(bookingID int) (entities.Booking, error) {
	var booking entities.Booking
	err := bookingRepository.gormDB.First(&booking, bookingID).Error
	if err != nil {
		return entities.Booking{}, nil
	}

	return booking, nil
}

func (bookingRepository *bookingRepository) GetAllBooking() ([]entities.Booking, error) {
	var bookings []entities.Booking
	err := bookingRepository.gormDB.Find(&bookings).Error
	if err != nil {
		return []entities.Booking{}, err
	}

	return bookings, nil
}

func (bookingRepository *bookingRepository) GetBookingByUser(userID int) ([]entities.Booking, error) {
	var bookings []entities.Booking
	err := bookingRepository.gormDB.Where("user_id = ?", userID).Find(&bookings).Error
	if err != nil {
		return []entities.Booking{}, err
	}

	return bookings, nil
}

func (bookingRepository *bookingRepository) GetBookingByHotel(hotelID int) ([]entities.Booking, error) {
	var bookings []entities.Booking
	err := bookingRepository.gormDB.Where("hotel_id = ?", hotelID).Find(&bookings).Error
	if err != nil {
		return []entities.Booking{}, err
	}

	return bookings, nil
}

func (bookingRepository *bookingRepository) DeleteBooking(bookingID int) error {
	err := bookingRepository.gormDB.Delete(&entities.Booking{}, bookingID).Error
	if err != nil {
		return err
	}

	return nil
}

func (bookingRepository *bookingRepository) DeleteBookingByHotelID(hotelID int) error {
	err := bookingRepository.gormDB.Where("hotel_id = ?", hotelID).Delete(&entities.Booking{}).Error
	if err != nil {
		return err
	}

	return nil
}

func (bookingRepository *bookingRepository) DeleteBookingByUserID(userID int) error {
	err := bookingRepository.gormDB.Where("user_id = ?", userID).Delete(&entities.Booking{}).Error
	if err != nil {
		return err
	}

	return nil
}

func (bookingRepository *bookingRepository) UpdateBooking(updBooking entities.Booking) error {
	err := bookingRepository.gormDB.Save(&updBooking).Error
	if err != nil {
		return err
	}

	return nil
}
