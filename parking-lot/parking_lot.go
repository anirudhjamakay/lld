package main

import (
	"fmt"
	"time"
)

// Enums
type VehicleType int

const (
	MotorCycle VehicleType = iota
	Car
	Truck
)

// Entities
type ParkingLot struct {
	floors  []*Floor
	tickets map[string]*Ticket
}

type Vehicle struct {
	vehicleType   VehicleType
	vehicleNumber string
}

type Ticket struct {
	ticketId  string
	vehicle   *Vehicle
	spot      *Spot
	entryTime int64 //UTC seconds
}

type Floor struct {
	floorId int
	Spots   []*Spot
}

type Spot struct {
	spotId      string
	vehicleType VehicleType
	vehicle     *Vehicle
	isAvailable bool
}

//Methods needed

func (this *ParkingLot) ParkVehicle(vehicle *Vehicle) *Ticket {
	//get available spots first
	spot := this.GetAvailableSpot(vehicle.vehicleType)
	if spot == nil {
		return nil
	}

	spot.isAvailable = false
	spot.vehicle = vehicle

	ticket := &Ticket{
		ticketId:  fmt.Sprintf("ticket-%d", time.Now().Unix()),
		spot:      spot,
		vehicle:   vehicle,
		entryTime: time.Now().Unix(),
	}

	this.tickets[ticket.ticketId] = ticket

	fmt.Println(fmt.Sprintf("successfully parked the vehicle :%s ", vehicle.vehicleNumber))
	return ticket
}

func (this *ParkingLot) UnPark(ticketID string) (int, error) {
	//calculate fees
	if _, ok := this.tickets[ticketID]; !ok {
		return 0, fmt.Errorf("Invalid Ticket Id")
	}

	ticket := this.tickets[ticketID]

	fees := this.CalculateFee(ticket)

	//free the spot
	ticket.spot.vehicle = nil
	ticket.spot.isAvailable = true

	//remove the ticket id from the ticket store
	delete(this.tickets, ticketID)

	fmt.Println(fmt.Sprintf("Please pay %d rupees", fees))

	return fees, nil
}

func (this *ParkingLot) GetAvailableSpot(vehicleType VehicleType) *Spot {

	for _, floor := range this.floors {
		for _, spot := range floor.Spots {
			if spot.isAvailable && spot.vehicleType == vehicleType {
				return spot
			}
		}
	}

	fmt.Println("No Available spots for vehicles")
	return nil
}

func (this *ParkingLot) CalculateFee(ticket *Ticket) int {
	noOfSecondsParked := time.Now().Unix() - ticket.entryTime

	switch ticket.vehicle.vehicleType {
	case MotorCycle:
		return int(noOfSecondsParked) * 1
	case Car:
		return int(noOfSecondsParked) * 4
	case Truck:
		return int(noOfSecondsParked) * 8
	default:
		return int(noOfSecondsParked) * 3
	}

}

func NewParkingLot(noOfFloors, noOfMotorCycleSpots, noOfCarSpots, noOfTruckSpots int) *ParkingLot {
	parkingLot := &ParkingLot{
		floors:  make([]*Floor, noOfFloors),
		tickets: make(map[string]*Ticket),
	}

	for index := 0; index < noOfFloors; index++ {
		spots := []*Spot{}
		for bikeSpot := 0; bikeSpot < noOfMotorCycleSpots; bikeSpot++ {
			spot := &Spot{
				spotId:      fmt.Sprintf("M-%d-%d", index+1, bikeSpot+1),
				vehicleType: MotorCycle,
				vehicle:     nil,
				isAvailable: true,
			}
			spots = append(spots, spot)
		}

		for carSpot := 0; carSpot < noOfCarSpots; carSpot++ {
			spot := &Spot{
				spotId:      fmt.Sprintf("C-%d-%d", index+1, carSpot+1),
				vehicleType: Car,
				vehicle:     nil,
				isAvailable: true,
			}
			spots = append(spots, spot)
		}

		for truckSpot := 0; truckSpot < noOfTruckSpots; truckSpot++ {
			spot := &Spot{
				spotId:      fmt.Sprintf("T-%d-%d", index+1, truckSpot+1),
				vehicleType: Truck,
				vehicle:     nil,
				isAvailable: true,
			}
			spots = append(spots, spot)
		}

		floor := Floor{
			Spots:   spots,
			floorId: index + 1,
		}

		parkingLot.floors[index] = &floor
	}

	return parkingLot

}

func main() {
	fmt.Println("Opening the Parking Lot....")
	parkingLot := NewParkingLot(3, 4, 4, 2)
	bikeTicket := parkingLot.ParkVehicle(&Vehicle{
		vehicleType:   MotorCycle,
		vehicleNumber: "BI10KE1234",
	})

	time.Sleep(4 * time.Second)
	parkingLot.UnPark(bikeTicket.ticketId)

	carTicket := parkingLot.ParkVehicle(&Vehicle{
		vehicleType:   Car,
		vehicleNumber: "C10AR1234",
	})

	time.Sleep(5 * time.Second)
	parkingLot.UnPark(carTicket.ticketId)

}
