package domain

import "errors"

type Tariff struct {
	mileageSurcharge                 int
	privilegedDriverSurchargePercent int
}

const (
	TariffStatusBasic TariffStatus = "basic"
	TariffStatusMax   TariffStatus = "max"
)

type TariffStatus string

func NewTariff() (Tariff, error) {
	return Tariff{}, nil
}

func (t Tariff) GetMileageSurcharge() (int, error) {
	if t.mileageSurcharge <= defaultTripSalary {
		return 0, errors.New("trip salary is too small")
	}

	return t.mileageSurcharge, nil
}
func (t Tariff) GetPrivilegedDriverSurchargePercent() (int, error) {
	return t.privilegedDriverSurchargePercent, nil
}

func (t Tariff) GetTariffStatus() (TariffStatus, error) {
	if t.mileageSurcharge <= defaultTripSalary {
		return "", errors.New("trip salary is too small")
	}

	if t.privilegedDriverSurchargePercent > 0 {
		return TariffStatusMax, nil
	}

	return TariffStatusBasic, nil
}
