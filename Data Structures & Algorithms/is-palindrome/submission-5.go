func isPalindrome(s string) bool {
	left := 0
	right := len(s) - 1
	s = strings.ToLower(s)
	for ;left <= right; {
		x, y := rune(s[left]), rune(s[right])

		if !isValidChar(x) {
			left++
			continue
		}
		if !isValidChar(y) {
			right--
			continue
		}
		if x != y {
			return false
		}
		left++
		right--
	}
	return true
}

func isValidChar(x rune) bool {
	return unicode.IsDigit(x) || isLetter(x)
}

func isLetter(x rune) bool {
	return (x >= 'A' && x <= 'Z') || (x >= 'a' && x <= 'z')
}
