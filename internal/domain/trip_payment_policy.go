package domain

type TripPaymentPolicy struct{}

func NewTripPaymentPolicy() (TripPaymentPolicy, error) {
	return TripPaymentPolicy{}, nil
}

func (p TripPaymentPolicy) CalculateSalary(tariff Tariff) (int, error) {
	tariffStatus, err := tariff.GetTariffStatus()
	if err != nil {
		return 0, err
	}
	salary, err := tariff.GetMileageSurcharge()
	if err != nil {
		return 0, err
	}
	if tariffStatus == TariffStatusBasic {
		return salary, nil
	}

	privilegedSurchargePercent, err := tariff.GetPrivilegedDriverSurchargePercent()
	if err != nil {
		return 0, err
	}

	return salary + salary*privilegedSurchargePercent/100, nil
}
