package string_code

var ROMAN = map[byte]int{
	'I': 1,
	'V': 5,
	'X': 10,
	'L': 50,
	'C': 100,
	'D': 500,
	'M': 1000,
}

func romanToInt(s string) int {
	n := len(s)
	if n <= 0 {
		return 0
	}
	ans := 0
	for i := range n - 1 {
		x, y := ROMAN[s[i]], ROMAN[s[i+1]]
		if x < y {
			ans -= x
		} else {
			ans += x
		}
	}
	return ans + ROMAN[s[n-1]]
}
