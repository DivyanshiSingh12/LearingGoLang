package main

import "fmt"

// implement an interface
type paymenter interface {
	//method
	makePayment(amount float32)
}

// struct
type payment struct {
	gateway paymenter
}

func (p payment) makePayment(amount float32) {

	// razorpayPaymentGW := razorPay{}
	// razorpayPaymentGW.makePayment(amount)
	// stripePaymentGw := stripe{}
	// stripePaymentGw.makePayment(amount)
	p.gateway.makePayment(amount)

}

type razorPay struct {
}

func (r razorPay) makePayment(amount float32) {
	//logic to make payment
	fmt.Println("making payment using razorPay", amount)

}

type stripe struct {
}

func (s stripe) makePayment(amount float32) {
	//logic to make payment
	fmt.Println("making payment using stripe", amount)
}

func main() {

	stripePayment := stripe{}

	newPayment := payment{
		gateway: stripePayment,
	}
	newPayment.makePayment(199.7)

}
