package main

import (
	"fmt"
)

func main() {
	var conferenceName = "Go Conference"

	const conferenceTickets = 50
	var remainingTickets = 50
	fmt.Printf("Welcome to %v booking application\n", conferenceName)
	fmt.Printf("We have total of %v tickets and %v are still available\n", conferenceTickets, remainingTickets)
	fmt.Printf("Get your tickets here to attend\n")
	fmt.Println("Enter your name:")

	var userName string
	fmt.Scan(&userName)
	fmt.Printf("Welcome %v to %v booking application\n", userName, conferenceName)
	fmt.Println("Enter your email:")
	var userEmail string
	fmt.Scan(&userEmail)
	fmt.Println("Enter your number of tickets:")
	var userTickets int
	fmt.Scan(&userTickets)
	fmt.Printf("Thank you %v for booking %v tickets. You will receive a confirmation email at %v\n", userName, userTickets, userEmail)
}
