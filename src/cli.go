package src

import (
	"fmt"
	"math/big"
	"strconv"
)

func Fibbo_Fact(n []string, mode string) {
	if len(n) < 2 {
		fmt.Println("Command too short. Please enter again.")
		return
	}
	num, err := strconv.Atoi(n[1])
	if err != nil {
		fmt.Println("Enter an integer.")
		return
	}

	if num > 0 && mode == "fibbo" {
		f := fibbo()
		var result int64
		for range num {
			result = f()
		}
		fmt.Println(result)
	} else if num >= 0 && mode == "fact" {
		f := factorial()
		result := big.NewInt(0)
		for i := 0; i <= num; i++ {
			result = big.NewInt(f())
		}
		fmt.Println(result)
	} else {
		fmt.Println("Enter a valid command.")
	}
}
