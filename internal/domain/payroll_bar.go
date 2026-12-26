package domain

import "github.com/google/uuid"

type PayrollBar struct {
	tripId uuid.UUID
	salary int
}

func NewPayrollBar(tripId uuid.UUID, salary int) PayrollBar {
	return PayrollBar{tripId, salary}
}
