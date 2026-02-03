package rabbit

import "github.com/streadway/amqp"

func DeclareBookingDeleteConsume(ch *amqp.Channel) (<-chan amqp.Delivery, error) {
	errThree := ch.ExchangeDeclare(
		"hotel.event",
		"topic",
		true,
		false,
		false,
		false,
		nil,
	)
	if errThree != nil {
		return nil, errThree
	}

	q, err := ch.QueueDeclare(
		"booking_delete_queue",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return nil, err
	}

	err = ch.QueueBind(
		q.Name,
		"hotel.deleted", // routing key
		"hotel.event",
		false,
		nil,
	)
	if err != nil {
		return nil, err
	}

	hotelID, _ := ch.Consume(
		"booking_delete_queue",
		"",
		false,
		false,
		false,
		false,
		nil,
	)

	return hotelID, nil
}
