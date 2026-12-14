package main

import (
	"assignment1_ap1/task1/loan"
	"fmt"
	"io"
	"os"
)

var (
	loans, valid, invalid, fees, maxFee = 0, 0, 0, 0, 0
)

func main() {
	defer printSummary()

	input := os.Stdin

	for {
		var period, kept int
		n, err := fmt.Fscan(input, &period, &kept)

		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Println("input error: expected integer")
			return
		}
		if n != 2 {
			fmt.Println("input error: expected two integers")
			return
		}

		loans++
		validPeriod, reason := loan.ValidatePeriod(period)
		if !validPeriod {
			invalid++
			fmt.Printf("#%d: period=%d: %s\n", loans, period, reason)
		} else {
			valid++
			daysLate, feedback := loan.CalculateDaysLate(period, kept)
			fee := loan.LateFee(daysLate)
			fmt.Printf("#%d: period=%d, kept=%d: %s, fee %d KZT\n", loans, period, kept, feedback, fee)

			fees += fee
			if fee > maxFee {
				maxFee = fee
			}
		}
	}
}

func printSummary() {
	fmt.Printf("\nSummary: %d loans, %d valid, %d invalid, total fees %d KZT, max fee %d KZT",
		loans, valid, invalid, fees, maxFee)
}
