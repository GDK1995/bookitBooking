package main

import (
	"bookitBooking/entities"
	"bookitBooking/entitiesDTO"
	"bookitBooking/handlers"
	"bookitBooking/rabbit"
	"bookitBooking/repositories"
	"bookitBooking/services"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/streadway/amqp"
	"gorm.io/driver/postgres"

	"gorm.io/gorm"
)

var gormDB *gorm.DB

func InitDB() {
	connection := "user=postgres password=Postgresql1995! dbname=bookitBooking host=booking-db port=5432 sslmode=disable"
	var err error

	for i := 1; i <= 15; i++ {
		gormDB, err = gorm.Open(postgres.Open(connection), &gorm.Config{})
		if err == nil {
			fmt.Println("Connected to DB")
			break
		}
		fmt.Print("DB not ready, retry:", i, err)
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		log.Fatal("Failed to connect to DB:", err)
	}

	gormDB.Exec(`
            DO $$
            BEGIN
                IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'status') THEN
                    CREATE TYPE status AS ENUM ('pending', 'confirmed', 'paid', 'canceled', 'completed');
                END IF;
            END$$;
        `)

	errTwo := gormDB.AutoMigrate(&entities.Booking{})
	if errTwo != nil {
		fmt.Println("Failed to auto-migrate:", errTwo)
	}
}

func CloseDB() {
	db, err := gormDB.DB()
	if err != nil {
		return
	}

	errTwo := db.Close()
	if errTwo != nil {
		return
	}
}

func main() {
	InitDB()
	defer CloseDB()

	rabbitURL := "amqp://guest:guest@rabbitmq:5672/"
	conn, err := amqp.Dial(rabbitURL)
	if err != nil {
		fmt.Println(err, "Failed to connect to RabbitMQ")
	}
	defer conn.Close()

	//booking delete consume
	bookingDeleteCh, errTwo := conn.Channel()
	if errTwo != nil {
		log.Fatal("Channel error ", errTwo)
	}
	defer bookingDeleteCh.Close()

	hotelIDMsgs, errThree := rabbit.DeclareBookingDeleteConsume(bookingDeleteCh)
	if errThree != nil {
		fmt.Println("Failed")
	}

	var bookingRepository repositories.BookingRepository
	bookingRepo := repositories.NewBookingRepository(gormDB)
	bookingRepository = bookingRepo

	var bookingService services.BookingService
	bookingServ := services.NewBookingService(bookingRepository)
	bookingService = bookingServ

	var bookingHandler handlers.BookingHandler
	bookngHandl := handlers.NewBookingHandler(bookingService)
	bookingHandler = bookngHandl

	go func() {
		for hotelIDMsg := range hotelIDMsgs {
			var hotelIDDTO entitiesDTO.HotelID
			errFour := json.Unmarshal(hotelIDMsg.Body, &hotelIDDTO)
			if errFour != nil {
				continue
			}
			fmt.Println("consume", hotelIDDTO)
			errTen := bookingService.DeleteBookingByHotelIDS(hotelIDDTO.HotelID)
			if errTen != nil {
				hotelIDMsg.Nack(false, true)
				continue
			}
			hotelIDMsg.Ack(false)
		}
	}()

	router := mux.NewRouter()
	router.HandleFunc("/booking", bookingHandler.GetAllBookingGet).Methods("GET")
	router.HandleFunc("/booking", bookingHandler.AddBookingPost).Methods("POST")
	router.HandleFunc("/booking", bookingHandler.UpdateBookingPatch).Methods("PATCH")
	router.HandleFunc("/booking/{id}", bookingHandler.DeleteBookingDelete).Methods("DELETE")
	router.HandleFunc("/booking-hotel/{hotel_id}", bookingHandler.GetBookingByHotelGet).Methods("GET")
	router.HandleFunc("/booking-hotel/{hotel_id}", bookingHandler.DeleteBookingByHotelIDDelete).Methods("DELETE")
	router.HandleFunc("/booking-user/{user_id}", bookingHandler.GetBookingByUserGet).Methods("GET")

	server := http.Server{
		Addr:    ":5054",
		Handler: router,
	}
	errFive := server.ListenAndServe()
	if errFive != nil {
		log.Fatal("Server can not start : ", errFive)
	}
}
