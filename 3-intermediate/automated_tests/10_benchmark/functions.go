package some_package

import("strings")

// strings are immutable, so do += creates a new string and copies everything again, taking a long time
func JoinWithPlus(words []string)string{
	result := ""
	for _, word := range(words) {
		result += word
	}
	return result
}

// Builder has an internal buffer that grows only when necessary
func JoinWithBuilder(words []string)string{
	var sb strings.Builder
	for _, word := range(words) {
		sb.WriteString(word)
	}
	return sb.String()
}

// if we know the final size, we can reserve all the memory just once
func JoinWithBuilderGrow(words []string)string{
	size := 0
	for _, word := range(words) {
		size += len(word)
	}

	var sb strings.Builder
	sb.Grow(size) // creates a buffer with the exact size we need
	for _, word := range(words) {
		sb.WriteString(word)
	}
	return sb.String()
}
