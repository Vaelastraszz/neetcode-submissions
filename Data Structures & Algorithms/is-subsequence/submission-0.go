func isSubsequence(s string, t string) bool {
    chars := []rune(s)
    pointeur := 0

    for _, char := range t {

        if pointeur == len(chars) {
            break
        }

        if char == chars[pointeur] {
            pointeur++
        }
    }

    return pointeur == len(chars)
}
