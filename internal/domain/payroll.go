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

type PayrollBar struct {
	tripId uuid.UUID
	salary int
}

type Payroll struct {
	id        uuid.UUID
	driverId  uuid.UUID
	startDate time.Time
	endDate   time.Time
	status    PayrollStatus
	bars      []PayrollBar
}

func NewPayroll(driverId uuid.UUID, startDate time.Time, endDate time.Time, status PayrollStatus) (*Payroll, error) {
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
		status:    status,
		bars:      make([]PayrollBar, 0),
	}
	return payroll, nil
}

func (p *Payroll) ID() uuid.UUID         { return p.id }
func (p *Payroll) StartDate() time.Time  { return p.startDate }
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

func (p *Payroll) SetStatusPayed(status PayrollStatus) error {
	if p.Status() == PayrollStatusPayed {
		return errors.New("payroll already payed")
	}

	p.status = status
	return nil
}

func (p *Payroll) CalculateSum() (int, error) {
	trips := make([]*Trip, 0) // select * from trips where условие_по_датам
	sum := 0
	tripPaymentPolicy, err := NewTripPaymentPolicy()
	if err != nil {
		return 0, err
	}

	for _, t := range trips {
		tariff, err := NewTariff() // как правильно создавать? передавать поездку в конструктор?
		if err != nil {
			return 0, err
		}
		salary, err := tripPaymentPolicy.CalculateSalary(tariff)
		if err != nil {
			return 0, err
		}
		p.bars = append(p.bars, PayrollBar{t.id, salary})
		sum += salary
	}

	return sum, nil
}
