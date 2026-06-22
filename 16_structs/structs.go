package main

import (
	"fmt"
	"time"
)

//structs are like creating a data structure

type customer struct {
	name  string
	phone string
}

// Order Struct
type order struct {
	id        string
	amount    float32
	status    string
	createdAt time.Time // nanosecond precision
	customer
}

// reciever type
func (o *order) changeStatus(status string) {

	o.status = status

}

//Creating an instance for order

func newOrder(id string, amount float32, status string) *order {

	myOrder := order{
		id:     id,
		amount: amount,
		status: status,
	}

	return &myOrder

}

func main() {

	//we will make instance
	// newCustomer := customer{

	// }
	newOrder := order{
		id:     "1",
		amount: 90,
		status: "recieved",
		customer: customer{
			name:  "John",
			phone: "122345678",
		},
	}

	newOrder.customer.name = "Robin"
	// myOrder := newOrder("1", 500.00, "Paid")
	// fmt.Println(*myOrder)

	// language := struct {
	// 	name   string
	// 	isGood bool
	// }{"golang", true}

	fmt.Println(newOrder)
	// myOrder := order{
	// 	id:     "1",
	// 	amount: 500.00,
	// 	status: "placed",
	// }

	// myOrder.createdAt = time.Now()
	// myOrder.changeStatus("Confirmed")

	// //get a field
	// fmt.Println(myOrder.status)

	// myOrder2 := order{
	// 	id:        "2",
	// 	amount:    480,
	// 	status:    "Delivered",
	// 	createdAt: time.Now(),
	// }

	// myOrder.status = "paid"

	// fmt.Println("Order struct", myOrder)
	// fmt.Println("Order struct", myOrder2)

}
