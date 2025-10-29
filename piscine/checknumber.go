package piscine

func CheckNumber(arg string) bool {
	for i := 0; i < len(arg); i++ {
		char := arg[i]
		if char >= '0' && char <= '9' {
			return true
		}
	}
	return false
}
