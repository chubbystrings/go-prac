package array

import (
	"errors"
	"fmt"
)

type Product struct {
	title string
	id    string
	price float64
}

func main() {
	hobbies := [3]string{"reading", "coding", "surfing"} //1
	fmt.Println(hobbies)
	fmt.Println(hobbies[0]) // #2

	
	fmt.Println(hobbies[1:])

	dynamicCourse := []string{"senior", "staff"} //#5
	dynamicCourse[len(dynamicCourse)-1] = "new staff"
	dynamicCourse = append(dynamicCourse, "added staff")
	fmt.Println(dynamicCourse)

	product1, err := New("new 1", 89.00)
	product2, err2 := New("new 2", 40.00)
	product3, err3 := New("new 3", 20.00)

	if err != nil || err2 != nil || err3 != nil {
		fmt.Println(err)
		return
	}

	newProduct := []Product{product1, product2}

	fmt.Println(newProduct)

	newProduct = append(newProduct, product3)

	fmt.Println(newProduct)

}

func New(title string, price float64) (Product, error) {
	if title == "" {
		return Product{}, errors.New("Invalid")
	}

	product := Product{
		title: title,
		price: price,
		id:    "ghhdgdhhd",
	}

	return product, nil
}

// Time to practice what you learned!

// 1) Create a new array (!) that contains three hobbies you have
// 		Output (print) that array in the command line.
// 2) Also output more data about that array:
//		- The first element (standalone)
//		- The second and third element combined as a new list
// 3) Create a slice based on the first element that contains
//		the first and second elements.
//		Create that slice in two different ways (i.e. create two slices in the end)
// 4) Re-slice the slice from (3) and change it to contain the second
//		and last element of the original array.
// 5) Create a "dynamic array" that contains your course goals (at least 2 goals)
// 6) Set the second goal to a different one AND then add a third goal to that existing dynamic array
// 7) Bonus: Create a "Product" struct with title, id, price and create a
//		dynamic list of products (at least 2 products).
//		Then add a third product to the existing list of products.
