func finalPrices(prices []int) []int {
    result := make([]int, len(prices))

    for i, x := range prices {
        result[i] = x

        for _, next := range prices[i+1:] {
            if next <= x {
                result[i] -= next
                break
            }
        }
    }

    return result
}