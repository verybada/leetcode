package appendanddelete

func appendAndDelete(s string, t string, k int32) string {
	commonPrefix := 0
	for i := 0; i < len(s); i++ {
		if i >= len(t) {
			break
		}

		if s[i] != t[i] {
			break
		}
		commonPrefix += 1
	}

	if k > int32(len(s)+len(t)) {
		return "Yes"
	}

	deleteFromS := len(s) - commonPrefix
	appendToT := len(t) - commonPrefix
	minOps := int32(deleteFromS + appendToT)

	if minOps > k {
		return "No"
	}

	if (k-minOps)%2 == 0 {
		return "Yes"
	}
	return "No"
}
