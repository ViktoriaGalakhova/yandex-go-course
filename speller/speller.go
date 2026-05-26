//go:build !solution

package speller

var (
	digits = []string{
		"", "one", "two", "three", "four", "five",
		"six", "seven", "eight", "nine", "ten",
		"eleven", "twelve", "thirteen", "fourteen", "fifteen",
		"sixteen", "seventeen", "eighteen", "nineteen",
	}
	tens = []string{
		"", "", "twenty", "thirty", "forty", "fifty",
		"sixty", "seventy", "eighty", "ninety",
	}
)

func less999(val int64) string {
	result := ""
	hundreds := val / 100
	twoRanks := val % 100
	if hundreds != 0 {
		result += digits[hundreds] + " hundred "
	}
	if twoRanks < 20 {
		result += digits[twoRanks]
	} else {
		ten := twoRanks / 10
		digit := twoRanks % 10
		if digit != 0 {
			result += tens[ten] + "-" + digits[digit]
		} else {
			result += tens[ten]
		}
	}
	return result
}

func Spell(n int64) string {
	var answer string
	result := []string{"", " thousand ", " million ", " billion "}
	i := 0

	if n < 0 {
		answer += "minus "
		n = -1 * n
	}
	if n == 0 {
		return "zero"
	}

	for n >= 0 && i < 4 {
		current := n % 1000
		if current == 0 {
			result[i] = ""
		} else if current != 0 && i == 0 {
			result[i] = less999(current)
		} else {
			result[i] = less999(current) + result[i]
		}
		n /= 1000
		i++
	}

	answer += result[3] + result[2] + result[1] + result[0]

	if len(answer) > 0 && answer[len(answer)-1] == ' ' {
		answer = answer[:len(answer)-1]
	}

	return answer
}
