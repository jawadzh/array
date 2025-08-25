package main

import "fmt"

func main() {
	// cread array with 4 names and print it
	var names [4]string
	names[0] = "jawad"
	names[1] = "ayman"
	names[2] = "hamza"
	names[3] = "achraf"
	for _, r := range names {
		fmt.Println(r)
	}
	// creat array with 6 numbers
	 numbers := [6]int{1,2,3,4,5,6}
	 sum:= numbers[0]+numbers[1]+numbers[2]+numbers[3]+numbers[4]+numbers[5]
	 fmt.Println(sum)
	 //edit
	names[1]= "jawad2"
	numbers[0]=6
		for _, r := range names {
		fmt.Println(r)
	}
	 sum= numbers[0]+numbers[1]+numbers[2]+numbers[3]+numbers[4]+numbers[5]
	fmt.Println(sum)
	
}


