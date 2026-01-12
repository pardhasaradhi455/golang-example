package main

import "fmt"

func main() {
	result := code(3, []int{1, 2, 3}, []int{1, 2, 3})
	fmt.Println(result)
	sum := printFibonacci(5)
	sum2 := fibonaccirec(0, 1, 5, 0)
	fmt.Printf("sum = %d, ", sum)
	fmt.Printf("sum = %d", sum2)
}

func code(n int, input1, input2 []int) int {
	var maxsum, res = 0, 0
	for i := 0; i < n; i++ {
		sum := 0
		for j := 0; j < n; j++ {
			sum += input1[i] * input2[j]
		}
		if sum > maxsum {
			maxsum = sum
			res = i
		}
	}
	return res
}

func printFibonacci(n int) int {
	var i, j, sum = 0, 1, 0
	//fmt.Printf("%d, ", i)
	for ; n != 0; n-- {
		//fmt.Printf("%d, ", j)
		sum += j
		var k = j
		j = j + i
		i = k
	}
	return sum
}

func fibonaccirec(i, j, n, sum int) int {
	sum = i + j
	if n == 0 {
		return sum
	}
	return fibonaccirec(j, sum, n-1, sum)
}
