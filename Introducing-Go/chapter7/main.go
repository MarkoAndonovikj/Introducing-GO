package main

// CHAPTER 7 Sturcts and Interfaces

//Structs, Fields, Methods

// func distance(x1, y1, x2, y2 float64) float64 {
// 	a := x2 - x1
// 	b := y2 - y1
// 	return math.Sqrt(a*a + b*b)
// }

// func rectangleArea(x1, y1, x2, y2 float64) float64 {
// 	l := distance(x1, y1, x2, y2)
// 	w := distance(x1, y1, x2, y2)
// 	return l * w
// }

// func circleArea(x, y, r float64) float64 {
// 	return math.Pi * r * r
//}

// func main() {
// 	var rx1, ry1 float64 = 0, 0
// 	var rx2, ry2 float64 = 10, 10
// 	var cx, cy, cr float64 = 0, 0, 5

// 	fmt.Println(rectangleArea(rx1, ry1, rx2, ry2))
// 	fmt.Println(circleArea(cx, cy, cr))
// }

// Stucts
// type Circle struct {
// 	x, y, r float64 //fields
// }

// var c Circle

// c:= Circle {
// 	x:0,y:0,r:5
// }

// c:= Circle{0,0,5}

//c:= &Circle{0,0,5} //using a pointer

// Fields
// func circleArea(c Circle) float64 {
// 	return math.Pi * c.r * c.r
// }

// func main() {
// 	c := Circle{0, 0, 5}
// 	fmt.Println(circleArea(c))
// }

// func circleArea(c *Circle) float64 {
// 	return math.Pi * c.r * c.r
// }

// func main() {
// 	c := Circle{0, 0, 5}
// 	fmt.Println(circleArea(&c))
// }

// Methods
// type Circle struct {
// 	x, y, r float64
// }
// type Rectangle struct {
// 	x1, y1, x2, y2 float64
// }
// type Triangle struct {
// 	s, a, b, c float64
// }

// func (t *Triangle) area() float64 {
// 	t.s = (t.a + t.b + t.c) / 2
// 	return math.Sqrt(t.s * (t.s - t.a) * (t.s - t.b) * (t.s - t.c))
// }

// func (c *Circle) area() float64 {
// 	return math.Pi * c.r * c.r
// }
// func (r *Rectangle) area() float64 {
// 	l := distance(r.x1, r.y1, r.x2, r.y2)
// 	w := distance(r.x1, r.y1, r.x2, r.y2)
// 	return l * w
// }

// func distance(x1, y1, x2, y2 float64) float64 {
// 	a := x2 - x1
// 	b := y2 - y1
// 	return math.Sqrt(a*a + b*b)
// }

// func main() {
// 	r := Rectangle{0, 0, 10, 10}
// 	c := Circle{0, 0, 5}
// 	t := Triangle{0, 2, 3, 4}
// 	fmt.Println(t.area())
// 	fmt.Println(c.area())
// 	fmt.Println(r.area())
// }

// Embeded Types
// type Person struct {
// 	Name string
// }

// func (p *Person) Talk() string {
// 	// p.Name = "Nina"
// 	return ("Hi, my name is " + p.Name)
// }

// type Android struct {
// 	Person //embedded type
// 	Model  string
// }

// func main() {
// 	// p := Person{"Marko"}
// 	a := Android{Person: Person{Name: "Marko"}}
// 	fmt.Println(a.Talk())
// 	// fmt.Println(a.Person.Talk())
// 	// fmt.Println(p.Talk())
// }

// a := new(Android)
// a.Person.Talk()
// //or
// a.Talk()

//------------

// type Person struct {
// 	Name string
// }

// type Android struct {
// 	*Person
// 	Model string
// }

// func (p *Person) talk() string {
// 	return "My name is " + p.Name
// }

// func main() {
// 	p := Person{"Marko"}
// 	a := Android{Person: &p, Model: ""}

// 	a.Name = "Bojan"
// 	fmt.Println(p.Name)
// }

// Interfaces
// type Circle struct {
// 	x, y, r float64
// }
// type Rectangle struct {
// 	x1, y1, x2, y2 float64
// }
// type Triangle struct {
// 	s, a, b, c float64
// }

// // ------------
// type Shape interface {
// 	area() float64 //method list
// }

// func totalArea(shapes ...Shape) float64 {
// 	var area float64
// 	for _, s := range shapes {
// 		area += s.area()
// 	}
// 	return area
// }

// // ------------
// func (t *Triangle) area() float64 {
// 	s := (t.a + t.b + t.c) / 2
// 	return math.Sqrt(s * (s - t.a) * (s - t.b) * (s - t.c))
// }

// func (c *Circle) area() float64 {
// 	return math.Pi * c.r * c.r
// }
// func (r *Rectangle) area() float64 {
// 	l := distance(r.x1, r.y1, r.x2, r.y2)
// 	w := distance(r.x1, r.y1, r.x2, r.y2)
// 	return l * w
// }

// func distance(x1, y1, x2, y2 float64) float64 {
// 	a := x2 - x1
// 	b := y2 - y1
// 	return math.Sqrt(a*a + b*b)
// }

// // ---------
// func main() {
// 	t := Triangle{0, 2, 3, 4}
// 	r := Rectangle{0, 0, 10, 10}
// 	c := Circle{0, 0, 5}
// 	fmt.Println(totalArea(&c, &r, &t))
// }

// MultiShape

// type Circle struct {
// 	x, y, r float64
// }

// func (c Circle) area() float64 {
// 	return math.Pi * c.r * c.r
// }

// type Rectangle struct {
// 	x, y, w, h float64
// }

// func (r Rectangle) area() float64 {
// 	return r.w * r.h
// }

// type Shape interface {
// 	area() float64
// }

// type MultiShape struct {
// 	shapes []Shape
// }

// func (m MultiShape) area() float64 {
// 	var total float64
// 	for _, s := range m.shapes {
// 		total += s.area()
// 	}
// 	return total
// }

// func main() {
// 	ms := MultiShape{
// 		shapes: []Shape{
// 			Circle{0, 0, 5},
// 			Rectangle{0, 0, 10, 10},
// 		},
// 	}
// 	fmt.Println(ms.area())
// }

///EXERCISE
//1. What’s the difference between a method and a function?
//2. Why would you use an embedded anonymous field instead of a normal named
//field?
//3. Add a new perimeter method to the Shape interface to calculate the perimeter of
//a shape. Implement the method for Circle and Rectangle.

//1. Methods have a reciever between the keyword and the name of the function
//also only methods can be promoted.

//2.We use embedded anonymous field because of the ability to reuse behaviour, promote methods,
//cleaner code and composition, and overriding when needed.

// 3.
// type Circle struct {
// 	x, y, r float64
// }

// type Rectangle struct {
// 	x, y, l, b float64
// }

// type Shape interface {
// 	perimeter() float64
// }

// func (c *Circle) perimeter() float64 {
// 	return math.Pi * 2 * c.r
// }

// func (r *Rectangle) perimeter() float64 {
// 	return 2 * (r.l + r.b)
// }

// type PerimeterResult struct {
// 	Shape     Shape
// 	Perimeter float64
// }

// func perimeters(shapes ...Shape) []PerimeterResult {
// 	results := []PerimeterResult{}
// 	for _, s := range shapes {
// 		results = append(results, PerimeterResult{
// 			Shape:     s,
// 			Perimeter: s.perimeter(),
// 		})
// 	}
// 	return results
// }
// func main() {
// 	c := Circle{0, 0, 5}
// 	r := Rectangle{0, 0, 10, 10}

// 	for _, res := range perimeters(&c, &r) {
// 		fmt.Printf("%T perimeter: %.2f\n", res.Shape, res.Perimeter)
// 	}
// }

//------------------------

// type Shape interface {
// 	perimeter() float64
// }
// type Circle struct {
// 	x, y, r float64
// }

// func (c Circle) perimeter() float64 {
// 	return math.Pi * 2 * c.r
// }

// type Rectangle struct {
// 	x, y, l, b float64
// }

// func (r Rectangle) perimeter() float64 {
// 	return 2 * (r.l + r.b)
// }

// type MultiShape struct {
// 	shapes []Shape
// }

// func (m MultiShape) perimeter() float64 {
// 	var total float64
// 	for _, s := range m.shapes {
// 		total += s.perimeter()
// 	}
// 	return total
// }

// func main() {
// 	ms := MultiShape{
// 		shapes: []Shape{
// 			Circle{0, 0, 5},
// 			Rectangle{0, 0, 10, 10},
// 		},
// 	}
// 	fmt.Println(ms.perimeter())
// }
