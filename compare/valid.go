package compare

func Valid(pattern string) bool {
	return parsePattern(pattern) != nil || parseDeclPattern(pattern) != nil
}
