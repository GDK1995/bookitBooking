package handlers

import (
	"bookitBooking/entities"
	"bookitBooking/services"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type BookingHandler interface {
	AddBookingPost(w http.ResponseWriter, r *http.Request)
	DeleteBookingDelete(w http.ResponseWriter, r *http.Request)
	DeleteBookingByHotelIDDelete(w http.ResponseWriter, r *http.Request)
	UpdateBookingPatch(w http.ResponseWriter, r *http.Request)
	GetAllBookingGet(w http.ResponseWriter, r *http.Request)
	GetBookingByUserGet(w http.ResponseWriter, r *http.Request)
	GetBookingByHotelGet(w http.ResponseWriter, r *http.Request)
}

type bookingHandler struct {
	bookingService services.BookingService
}

func NewBookingHandler(bookingService services.BookingService) BookingHandler {
	return &bookingHandler{bookingService: bookingService}
}

func (bookingHandler *bookingHandler) AddBookingPost(w http.ResponseWriter, r *http.Request) {
	fmt.Println("ok")
	var booking entities.Booking
	err := json.NewDecoder(r.Body).Decode(&booking)
	if err != nil {
		fmt.Println("err", err)
		return
	}

	fmt.Println("book", booking)

	errTwo := bookingHandler.bookingService.AddBookingS(booking)
	if errTwo != nil {
		return
	}
}

func (bookingHandler *bookingHandler) DeleteBookingDelete(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	strID := vars["id"]

	id, err := strconv.Atoi(strID)
	if err != nil {
		return
	}

	errTwo := bookingHandler.bookingService.DeleteBookingS(id)
	if errTwo != nil {
		return
	}
}

func (bookingHandler *bookingHandler) DeleteBookingByHotelIDDelete(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	strID := vars["hotel_id"]

	hotelID, err := strconv.Atoi(strID)
	if err != nil {
		return
	}

	errTwo := bookingHandler.bookingService.DeleteBookingByHotelIDS(hotelID)
	if errTwo != nil {
		return
	}
}

func (bookingHandler *bookingHandler) UpdateBookingPatch(w http.ResponseWriter, r *http.Request) {
	var updBooking entities.Booking
	err := json.NewDecoder(r.Body).Decode(&updBooking)
	if err != nil {
		return
	}

	errTwo := bookingHandler.bookingService.UpdateBookingS(updBooking)
	if errTwo != nil {
		return
	}
}

func (bookingHandler *bookingHandler) GetAllBookingGet(w http.ResponseWriter, r *http.Request) {
	bookings, err := bookingHandler.bookingService.GetAllBookingS()
	if err != nil {
		return
	}

	errTwo := json.NewEncoder(w).Encode(&bookings)
	if errTwo != nil {
		return
	}
}

func (bookingHandler *bookingHandler) GetBookingByUserGet(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	strID := vars["user_id"]

	userID, err := strconv.Atoi(strID)
	if err != nil {
		return
	}

	bookings, errThree := bookingHandler.bookingService.GetBookingByUserS(userID)
	if errThree != nil {
		return
	}

	errTwo := json.NewEncoder(w).Encode(&bookings)
	if errTwo != nil {
		return
	}
}

func (bookingHandler *bookingHandler) GetBookingByHotelGet(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	strID := vars["hotel_id"]

	hotelID, err := strconv.Atoi(strID)
	if err != nil {
		return
	}

	bookings, errTwo := bookingHandler.bookingService.GetBookingByHotelS(hotelID)
	if errTwo != nil {
		return
	}

	errThree := json.NewEncoder(w).Encode(&bookings)
	if errThree != nil {
		return
	}
}
