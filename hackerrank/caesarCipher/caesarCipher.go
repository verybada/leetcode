package caesarcipher

func caesarCipher(s string, k int32) string {
	output := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		char := s[i]
		var newChar int32
		if char >= 'a' && char <= 'z' {
			newChar = 'a' + (int32(char-'a')+k)%26
		} else if char >= 'A' && char <= 'Z' {
			newChar = 'A' + (int32(char-'A')+k)%26
		} else {
			newChar = int32(char)
		}
		output[i] = byte(newChar)
	}

	return string(output)
}
