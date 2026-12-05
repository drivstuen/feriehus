package main

import "github.com/drivstuen/feriehus/handler"

func main() {
	srv := handler.CreateHandler()

	srv.InitApartments(apartmentsJSON)

	srv.CreateGinGroup(templateFS)
}
