// Package application coordinates transport with the school.
package application

const (
	ListShuttles  = "transport.shuttle.read"
	ListRiders    = "transport.rider.read"
	ChildRides    = "transport.ride.read"
	AddShuttle    = "transport.shuttle.create"
	ChangeShuttle = "transport.shuttle.update"
	DepartShuttle = "transport.trip.start"
	MarkRider     = "transport.trip.mark"
	FinishShuttle = "transport.trip.finish"
)
