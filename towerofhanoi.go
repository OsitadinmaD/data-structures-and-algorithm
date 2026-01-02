package craddle

import "fmt"

func TowerOfHanoi(n int, from, aux, to rune) {
	if n == 1 {
		return
	} else {
		TowerOfHanoi(n-1, from, aux, to)
		fmt.Println(n, "from: ", string(from), "aux: ", string(aux), "to: ", string(to))
		TowerOfHanoi(n-1, aux, from, to)
	}
}
