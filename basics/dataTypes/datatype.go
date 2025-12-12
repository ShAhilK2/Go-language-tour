package main

import "fmt"

var middleware = "Kataria"

type Employee struct {
	FirstName string
	LastName  string
	Age       int
}

func main() {
	fmt.Println("DataTypes : ")

	fmt.Println("Hello" + "World")
	fmt.Println(200 * 300)

	fmt.Println("180.18/2.0", 180.18/2.0)
	fmt.Println(true && false)
	fmt.Println(true || false)
	fmt.Println(!true)

	// Variable
	var age int
	var name string = "Sk"
	var name1 = "jannie"

	count := 10
	lastName := "Kataria"

	fmt.Println(age, name, name1, count, lastName)

	middleware := "change"

	fmt.Println(middleware)

	// Default Values
	// Numeric Types :  0
	// Boolean Types : false
	// String Type :  ""
	// Pointers , slices , maps , functions and structs : nil

	// Scopes
	// Block Scope

	// fmt.Println(firstName)

	printName()

	// Naming Conventions

	// Pascal
	// Eg :  CalulcatePercentage ,UserInfo , NewHTTPRequest
	// Structs,Interface and enums
	// snake_case
	// Eg : user_id,first_name,project_name,http_request

	// UPPERCASE
	// use for an constant

	// camelCase or mixedCase
	// Eg : javaScript,htmlDocument, isValid

	const MAXRETRIES = 23
	var employeeId = 1
	fmt.Println("Employee Id : ", employeeId)

}

func printName() {
	firstName := "Micheal"
	fmt.Println(firstName)
}
