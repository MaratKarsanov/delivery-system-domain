package domain

import "github.com/pkg/errors"

type Tariff struct {
	mileageSurcharge                 int
	privilegedDriverSurchargePercent int
}

const (
	TariffStatusBasic TariffStatus = "basic"
	TariffStatusMax   TariffStatus = "max"
)

type TariffStatus string

func NewTariff() Tariff {
	return Tariff{}
}

func (t Tariff) GetMileageSurcharge() (int, error) {
	if t.mileageSurcharge <= defaultTripSalary {
		return 0, errors.Wrap(ErrInvalidParams, "domain.Tariff.GetMileageSurcharge: trip salary is too small")
	}

	return t.mileageSurcharge, nil
}
func (t Tariff) GetPrivilegedDriverSurchargePercent() (int, error) {
	return t.privilegedDriverSurchargePercent, nil
}

func (t Tariff) GetTariffStatus() (TariffStatus, error) {
	if t.mileageSurcharge <= defaultTripSalary {
		return "", errors.Wrap(ErrInvalidParams, "domain.Tariff.GetTariffStatus: trip salary is too small")
	}

	if t.privilegedDriverSurchargePercent > 0 {
		return TariffStatusMax, nil
	}

	return TariffStatusBasic, nil
}
