//go:build !solution

package hotelbusiness

import "sort"

type Guest struct {
	CheckInDate  int
	CheckOutDate int
}

type Load struct {
	StartDate  int
	GuestCount int
}

func ComputeLoad(guests []Guest) []Load {
	changes := make(map[int]int)
	for _, g := range guests {
		changes[g.CheckInDate]++
		changes[g.CheckOutDate]--
	}

	dates := make([]int, 0, len(changes))

	for date := range changes {
		dates = append(dates, date)
	}
	sort.Ints(dates)
	curentVal := 0
	var result []Load
	for _, date := range dates {
		if changes[date] != 0 {
			curentVal += changes[date]
			result = append(result, Load{date, curentVal})
		}

	}
	return result
}
