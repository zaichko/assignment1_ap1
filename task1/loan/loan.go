package loan

import (
	"fmt"
)

const MaxDays, GraceDays, LowRateUntil = 30, 3, 10
const RateLow, RateHigh, MaxFee = 100, 200, 3000

func ValidatePeriod(days int) (bool, string) {
	if days <= 0 {
		return false, "invalid (a loan must last at least 1 day)"
	}
	if days > MaxDays {
		return false, "invalid (the maximum is 30 days)"
	}

	return true, ""
}

func LateFee(daysLate int) int {
	if daysLate <= GraceDays {
		return 0
	}

	lowDays := daysLate - GraceDays
	if lowDays > LowRateUntil-GraceDays {
		lowDays = LowRateUntil - GraceDays
	}
	fee := lowDays * RateLow

	if daysLate > LowRateUntil {
		highDays := daysLate - LowRateUntil
		if highDays > (MaxFee-fee)/RateHigh {
			return MaxFee
		}
		fee += highDays * RateHigh
	}

	return fee
}

func CalculateDaysLate(loanPeriod, keptDays int) (int, string) {
	daysLate := keptDays - loanPeriod
	if daysLate <= 0 {
		return 0, "on time"
	}

	return daysLate, fmt.Sprintf("%d days late", daysLate)
}
