func finalPrices(prices []int) []int {

    pile := []int{}
    result := make([]int, len(prices))

    for i, val := range prices {

        for len(pile) > 0 && val <= prices[pile[len(pile)-1]] {

            dernierPos := len(pile) - 1
            dernier := pile[dernierPos]

            prixRed := prices[dernier] - val
            result[dernier] = prixRed

            pile = pile[:dernierPos]
        }

        pile = append(pile, i)
    }

    for _, pileElem := range pile {
        result[pileElem] = prices[pileElem]
    }

    return result
}
