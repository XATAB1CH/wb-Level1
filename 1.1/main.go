package main

import (
	"fmt"
	"strconv"
)

// Базовая "родительская" структура
type House struct {
	Street      string
	HouseNumber int
}

// Метод базовой структуры
func (h House) GetAddress() string {
	return h.Street + " " + strconv.Itoa(h.HouseNumber)
}

func (h *House) SetHouseNumber(num int) {
	h.HouseNumber = num
}

// "Дочерняя" структура: встраиваем House
type Apartment struct {
	House
	Floor           int
	ApartmentNumber int
}

// Метод дочерней структуры. Наследуем поле родительской структуры HouseNumber
func (a Apartment) GetHouseNumberAndFloor() string {
	return strconv.Itoa(a.HouseNumber) + " " + strconv.Itoa(a.Floor)
}

// Переопределение метода GetAddress базовой структуры
func (a Apartment) GetAddress() string {
	return a.Street + " " + strconv.Itoa(a.HouseNumber) + " квартира № " + strconv.Itoa(a.ApartmentNumber)
}

func main() {
	apartment := Apartment{
		House: House{
			Street:      "Ленина",
			HouseNumber: 1,
		},
		Floor:           2,
		ApartmentNumber: 4,
	}

	apartment.SetHouseNumber(8)
	fmt.Println(apartment.GetHouseNumberAndFloor())
	fmt.Println(apartment.GetAddress())       // переопределенный метод
	fmt.Println(apartment.House.GetAddress()) // прямой вызов метода родительской структуры (без номера квартиры)
}
