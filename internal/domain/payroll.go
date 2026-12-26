package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

const (
	PayrollStatusCreated PayrollStatus = "created"
	PayrollStatusPayed   PayrollStatus = "payed"
)

type PayrollStatus string

type Payroll struct {
	id        uuid.UUID
	driverId  uuid.UUID
	startDate time.Time
	endDate   time.Time
	status    PayrollStatus
	bars      []PayrollBar
}

func NewPayroll(driverId uuid.UUID, startDate time.Time, endDate time.Time) (*Payroll, error) {
	if driverId == uuid.Nil {
		return nil, errors.New("driverId is required")
	}
	if startDate.After(endDate) {
		return nil, errors.New("start date is after end date")
	}

	payroll := &Payroll{
		id:        uuid.New(),
		driverId:  driverId,
		startDate: startDate,
		endDate:   endDate,
		status:    PayrollStatusCreated,
		bars:      make([]PayrollBar, 0),
	}
	return payroll, nil
}

func (p *Payroll) ID() uuid.UUID         { return p.id }
func (p *Payroll) StartDate() time.Time  { return p.startDate }
func (p *Payroll) EndDate() time.Time    { return p.endDate }
func (p *Payroll) Status() PayrollStatus { return p.status }

func (p *Payroll) SetStartDate(startDate time.Time) error {
	if startDate.After(p.endDate) {
		return errors.New("start date is after end date")
	}

	p.startDate = startDate
	return nil
}

func (p *Payroll) SetEndDate(endDate time.Time) error {
	if p.startDate.After(endDate) {
		return errors.New("start date is after end date")
	}

	p.endDate = endDate
	return nil
}

func (p *Payroll) SetStatusPayed() error {
	if p.Status() == PayrollStatusPayed {
		return errors.New("payroll already payed")
	}

	p.status = PayrollStatusPayed
	return nil
}

func (p *Payroll) AddTrip(id uuid.UUID, salary int) error {
	if salary <= defaultTripSalary {
		return errors.New("salary is too small")
	}

	for _, bar := range p.bars {
		if bar.tripId == id {
			return errors.New("bar with this id already exists")
		}
	}

	p.bars = append(p.bars, NewPayrollBar(id, salary))
	return nil
}

func (p *Payroll) CalculateSum() (int, error) {
	sum := 0

	for _, b := range p.bars {
		sum += b.salary
	}

	return sum, nil
}
