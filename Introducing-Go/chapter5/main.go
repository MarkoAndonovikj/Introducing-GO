package main

import "fmt"

//CHAPTER 5 ARRAYS, SLICES, MAPS

//Arrays
// func main() {
// 	var x [5]int
// 	x[4] = 100
// 	fmt.Println(x)
// }

// func main() {
// 	var x [5]float64
// 	x[0] = 98
// 	x[1] = 93
// 	x[2] = 77
// 	x[3] = 82
// 	x[4] = 83

// 	var total float64 = 0
// 	// for i := 0; i < 5; i++ {
// 	// 	total += x[i]
// 	// }
// 	// fmt.Println(total / 5)

// }

// func main() {
// 	var x [5]float64
// 	x[0] = 98
// 	x[1] = 93
// 	x[2] = 77
// 	x[3] = 82
// 	x[4] = 83

// 	var total float64 = 0
// 	for i := 0; i < len(x); i++ {
// 		total += x[i]
// 	}
// 	fmt.Println(total / float64(len(x)))

// }

// func main() {
// 	x := [5]float64{
// 		98, 93, 77, 82, 83,
// 	}

// 	var total float64 = 0
// 	for _, value := range x {
// 		total += value
// 	}
// 	fmt.Println(total / float64(len(x)))

// }

//Slices

// func main() {
// 	x := make([]float64, 5, 10)
// 	fmt.Println(x)
// }

// func main() {
// 	arr := [5]float64{1, 2, 3, 4, 5}
// 	x := arr[2:3]
// 	fmt.Println(x)
// }

//append

// func main() {
// 	slice1 := []int{1, 2, 3}
// 	slice2 := append(slice1, 4, 5)
// 	fmt.Println(slice1, slice2)
// }

//copy

// func main() {
// 	slice1 := []int{1, 2, 3}
// 	slice2 := make([]int, 2)
// 	copy(slice2, slice1)
// 	fmt.Println(slice1, slice2)
// }

//Maps

// func main() {
// 	x := make(map[string]int)
// 	x["key"] = 10
// 	fmt.Println(x["key"])
// }

// func main() {
// 	x := make(map[int]int)
// 	x[1] = 10
// 	fmt.Println(len(x))
// }

// func main() {
// 	elements := make(map[string]string)
// 	elements["H"] = "Hydrogen"
// 	elements["He"] = "Helium"
// 	elements["Li"] = "Lithium"
// 	elements["Be"] = "Beryllium"
// 	elements["B"] = "Boron"
// 	elements["C"] = "Carbon"
// 	elements["N"] = "Nitrogen"
// 	elements["O"] = "Oxygen"
// 	elements["F"] = "Fluorine"
// 	elements["Ne"] = "Neon"

// 	// fmt.Println(elements["un"])
// 	if name, ok := elements["O"]; ok {
// 		fmt.Println(name, ok)
// 	}

// }
// func main() {
// 	elements := map[string]string{
// 		"H":  "Hydrogen",
// 		"He": "Helium",
// 		"Li": "Lithium",
// 		"Be": "Beryllium",
// 		"B":  "Boron",
// 		"C":  "Carbon",
// 		"N":  "Nitrogen",
// 		"O":  "Oxygen",
// 		"F":  "Fluorin",
// 	}
// 	fmt.Println(elements["H"])
// }

// func main() {
// 	elements := map[string]map[string]string{
// 		"H": map[string]string{
// 			"name":          "Hydrogen",
// 			"atomic number": "gas",
// 		},
// 		"Li": map[string]string{
// 			"name":          "Lithium",
// 			"atomic number": "solid",
// 		},
// 	}
// 	if el, ok := elements["Li"]; ok {
// 		fmt.Println(el["name"], el["state"])
// 	}
// }

// func main() {
// 	type Element struct {
// 		Name         string
// 		AtomicNumber int
// 		State        string
// 	}

// 	elements := map[string]Element{
// 		"H": {
// 			Name:         "Hydrogen",
// 			AtomicNumber: 1,
// 			State:        "gas",
// 		},
// 	}
// 	if el, ok := elements["H"]; ok {
// 		fmt.Println(el.Name, el.AtomicNumber, el.State)
// 	}
// }

//EXERCISE

//1. How do you access the fourth element of an array or slice?
//2. What is the length of a slice created using make([]int, 3, 9)?
//3. Given the following array, what would x[2:5] give you?
//x := [6]string{"a","b","c","d","e","f"}
//4. Write a program that finds the smallest number in this list:
//	x := []int{
//	48,96,86,68,
//  57,82,63,70,
//  37,34,83,27}

//1.Indexing stars from 0 not from 1, so in order do access the
//fourth element we need to use index 3
// func main() {
// 	x := [5]int{
// 		12, 32, 55, 65, 11,
// 	}
// 	fmt.Println(x[3])
// }

//2.The length of a slice created using make([]int, 3, 9) is 3, while the
//underlyng arrays length is 9

//3.The following array would start from the index 2 but end before index 5
// it would print c, d, e.
// func main() {
// 	arr := [6]string{"a", "b", "c", "d", "e", "f"}
// 	x := arr[2:5]
// 	fmt.Println(x)
// }

// 4.
// func main() {
// 	x := []int{
// 		48, 96, 86, 68, 57, 82, 63, 70,
// 		37, 34, 83, 27, 9,
// 	}
// 	smallest := x[0]

// 	for _, value := range x {
// 		if value < smallest {
// 			smallest = value
// 		}
// 	}
// 	fmt.Println("Smallest number is", (smallest))

// }

func main() {
	elements := map[string]map[string]string{
		"H": map[string]string{
			"name":  "Hydrogen",
			"state": "gas",
		},
		"O": map[string]string{
			"name":  "Oxugen",
			"state": "gas",
		},
	}
	if el, ok := elements["O"]; ok {
		fmt.Println(el["name"], el["state"])
	}
}
