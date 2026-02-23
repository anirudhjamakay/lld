# Parking Lot System Design

This folder contains the implementation of a Parking Lot System in Golang as part of Low-Level Design (LLD) interview preparation.

---

## Problem Statement

Design and implement a Parking Lot System that supports multiple floors and parking spots, allows parking and unparking of different types of vehicles, and calculates parking fees based on vehicle type and parking duration.

---

## Functional Requirements

* The parking lot should have multiple floors.
* Each floor should have multiple parking spots.
* The system should support multiple vehicle types:

  * MotorCycle
  * Car
  * Truck
* The system should allow parking of vehicles based on spot availability and vehicle type compatibility.
* The system should generate a parking ticket when a vehicle is parked.
* The system should allow unparking of vehicles using the ticket.
* The system should calculate parking fees based on:

  * Vehicle type
  * Parking duration
* The system should update spot availability after vehicle unparking.

---

## Non-Functional Requirements

* The design should be extensible:

  * New vehicle types can be added easily
  * New spot types can be added easily
* The design should be thread-safe.
* The design should be maintainable and modular.
* The design should follow good object-oriented design principles.

---

## Entities (To be updated after implementation)

* ParkingLot
* Floor
* Spot
* Vehicle
* Ticket

---

## Core Methods (To be updated after implementation)

* ParkVehicle()
* UnParkVehicle()
* CalculateFee()
* GetAvailableSpots()

---

## How to Run

```bash
go run main.go
```

---

## Sample Output

```
Opening the Parking Lot....
successfully parked the vehicle : TS1F646
Please pay rupees : 16
```

---


## Future Improvements

* Follow strong SOLID Principles
* Support multiple parking lots
* Add different pricing strategies (hourly / daily)
* Add reservation support
* Add payment integration 
* Add display boards for available spots
* Improve concurrency handling

---

## Design Patterns (Planned)

* Strategy Pattern (for pricing)
* Factory Pattern (for vehicle creation)
* Singleton Pattern (for parking lot instance)

---

