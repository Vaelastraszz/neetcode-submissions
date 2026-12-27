func finalPrices(prices []int) []int {
	
	if len(prices) == 1 {
		return prices
	}
	
	result := make([]int, len(prices))
	n := len(prices) - 1

	// on fait une boucle pour chaque element
	// ensuite on prend une vue des elements a droite de chaque element
	// on depile la vue jusqu a trouver un element plus petit ou la pile vide
	// on fait le calcul de reduction et on ajoute dans result avec la position d iteration

	for i, x := range prices {
		
		val := x
		
		if i < n {
			view := prices[i+1:]

			findElem : for len(view) > 0 {
				
				lastElem := view[0]
				
				if x >= lastElem {
					val -= lastElem
					break findElem
				}

				view = view[1:]

			}
		}

		result[i] = val
	}

	return result

}
