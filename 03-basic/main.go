package main

import "fmt"

const Tax = 0.16

func main() {
	var clientName string
	var clientEmail string
	var subtotal float64

	fmt.Println("Ticket por consola")
	fmt.Println("Nombre del cliente: ")
	fmt.Scan(&clientName)

	fmt.Println("Email del cliente: ")
	fmt.Scan(&clientEmail)

	fmt.Println("Subtotal productos: ")
	fmt.Scan(&subtotal)

	fmt.Println("------------------------------")
	fmt.Printf("Subtotal: %.2f\n", subtotal)
	fmt.Printf("Impuestos: %.2f\n", subtotal * Tax)
	fmt.Printf("Total: %.2f\n", subtotal * (1 + Tax))
	fmt.Println("------------------------------")

	// Ticket con impuestos
	// Nombre del cliente
	// Email cliente
	// Subtotal
	
	// Respuesta
	// subtotal
	// impuestos
	// total
}
