// Package application coordinates meals with the school.
package application

const (
	ListMealWeek      = "meals.service.read"
	ReadMealAllergies = "meals.allergy.read"
	PlanMeal          = "meals.service.create"
	ReviseMeal        = "meals.service.update"
	CancelMeal        = "meals.service.cancel"
	ReceiveMeal       = "meals.receipt.create"
	DistributeMeal    = "meals.handoff.update"
	FinishMeal        = "meals.service.close"
)
