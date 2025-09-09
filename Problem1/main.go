package main

import "fmt"

func main() {
	inputArray := []int{3, 2, 4}
	target := 6
	firstElementIdx, secondElementIdx := indexOfTwoNumbersWithTargetAsSum(inputArray, target)

	if firstElementIdx == -1 && secondElementIdx == -1 {
		fmt.Println("can't find index")
		return
	}

	fmt.Printf("Target: %v \nElement value: %v, index: %v \nElement value: %v, index: %v\n", target, inputArray[firstElementIdx], firstElementIdx, inputArray[secondElementIdx], secondElementIdx)

}

func indexOfTwoNumbersWithTargetAsSum(inputArray []int, target int) (int, int) {
	var firstElementIndex int = -1
	var secondElementIndex int = -1
	for i := range inputArray {

		fmt.Println(inputArray[i], i, target)

		for j := range inputArray {
			// Numbers in same index should be added to get results
			if j == i {
				continue
			}

			if inputArray[i]+inputArray[j] == target {
				firstElementIndex = i
				secondElementIndex = j
				break
			}

		}

		if firstElementIndex != -1 && secondElementIndex != -1 {
			break
		}
	}

	return firstElementIndex, secondElementIndex
}
