package main

//CHAPTER 8 Packages

//Strings

// Contains
// func main() {
// 	fmt.Println(strings.Contains("test", "es"))
// }

// Count
// func main() {
// 	fmt.Println(strings.Count("test es", "t"))
// }

// HasPrefix
// func main() {
// 	fmt.Println(strings.HasPrefix("test", "te"))
// }

// HasSuffix
// func main() {
// 	fmt.Println(strings.HasSuffix("test", "st"))
// }

// Index
// func main() {
// 	fmt.Println(strings.Index("test", "b"))
// }

// Join
// func main() {
// 	fmt.Println(strings.Join([]string{"a", "b"}, " c "))
// }

// Repeat
// func main() {
// 	fmt.Println(strings.Repeat("a"+"b", 5))
// }

// Replace
// func main() {
// 	fmt.Println(strings.Replace("testttt", "t", "b", 3))
// }

// Split
// func main() {
// 	fmt.Println(strings.Split("a-b-c-de", "-"))
// }

// ToLower
// func main() {
// 	fmt.Println(strings.ToLower("TEST"))
// }

// ToUpper
// func main() {
// 	fmt.Println(strings.ToUpper("test"))
// }

// Convert string to slice of bytes
// func main() {
// 	arr := []byte("test")
// 	str := string([]byte{'t', 'e', 's', 't'})
// 	fmt.Println(arr, str)
// }

// Input/Output
// Copy
// func Copy(dst Writer, src Reader) (written int64, err error)

// Buffer
// func main() {
// 	var buf bytes.Buffer
// 	buf.Write([]byte("test"))
// }

// Files and Folders

// Reading a file

// func main() {
// 	file, err := os.Open("test.txt")
// 	if err != nil {
// 		return
// 	}

// 	defer file.Close()

// 	stat, err := file.Stat()
// 	if err != nil {
// 		return
// 	}

// 	bs := make([]byte, stat.Size())
// 	_, err = file.Read(bs)
// 	if err != nil {
// 		return
// 	}
// 	str := string(bs)
// 	fmt.Println(str)
// }

// func main() {
// 	bs, err := ioutil.ReadFile("test.txt")
// 	if err != nil {
// 		return
// 	}
// 	str := string(bs)
// 	fmt.Println(str)
// }

//Creating a file

// func main() {
// 	file, err := os.Create("test.txt")
// 	if err != nil {
// 		return
// 	}
// 	defer file.Close()
// 	file.WriteString("test")
// }

// func main() {

// 	file, err := os.Create("test.txt")
// 	if err != nil {
// 		return
// 	}
// 	defer file.Close()
// 	file.WriteString("test")

// 	bs, err := ioutil.ReadFile("test.txt")
// 	if err != nil {
// 		return
// 	}

// 	str := string(bs)
// 	fmt.Println(str)
// }

// Get Contents of directory

// func main() {
// 	dir, err := os.Open(".")
// 	if err != nil {
// 		return
// 	}
// 	defer dir.Close()

// 	fileInfos, err := dir.Readdir(-1)
// 	if err != nil {
// 		return
// 	}

// 	for _, fi := range fileInfos {
// 		fmt.Println(fi.Name())

// 	}
// }

// Walk function

// func main() {
// 	filepath.Walk(".", func(path string, info os.FileInfo, err error) error {
// 		fmt.Println(path)
// 		return nil
// 	})
// }

// Errors

// func main() {
// 	err := errors.New("error message")
// }

// Containers and Sort

//List

// func main() {
// 	var x list.List
// 	x.PushBack(1)
// 	x.PushBack(2)
// 	x.PushBack(3)

// 	for e := x.Front(); e != nil; e = e.Next() {
// 		fmt.Println(e.Value.(int))
// 	}

// }

//Sort

// type Person struct {
// 	Name string
// 	Age  int
// }

// type ByAge []Person

// func (ps ByAge) Len() int {
// 	return len(ps)
// }
// func (ps ByAge) Less(i, j int) bool {
// 	return ps[i].Age > ps[j].Age
// }

// func (ps ByAge) Swap(i, j int) {
// 	ps[i], ps[j] = ps[j], ps[i]
// }

// func main() {
// 	kids := []Person{
// 		{"Jill", 9},
// 		{"Jack", 10},
// 		{"Black", 21},
// 		{"Cat", 33},
// 	}
// 	sort.Sort(ByAge(kids))
// 	fmt.Println(kids)
// }

// Hashes and Cryptography

// Servers

//TCP
//Listen

// type Listener interface {
// 	Accept() (c net.Conn, err error)
// 	Close() error
// 	Addr() net.Addr
// }

// func server() {
// 	ln, err := net.Listen("tcp", ":9999")
// 	if err != nil {
// 		fmt.Println(err)
// 		return
// 	}
// 	for {
// 		c, err := ln.Accept()
// 		if err != nil {
// 			fmt.Println(err)
// 			continue
// 		}
// 		go handleServerConnection(c)
// 	}
// }

// func handleServerConnection(c net.Conn) {
// 	var msg string
// 	err := gob.NewDecoder(c).Decode(&msg)
// 	if err != nil {
// 		fmt.Println(err)
// 	} else {
// 		fmt.Println("Received", msg)
// 	}
// 	c.Close()
// }

// func client() {
// 	c, err := net.Dial("tcp", "127.0.0.1:9999")
// 	if err != nil {
// 		fmt.Println(err)
// 		return
// 	}

// 	msg := "Hello World"
// 	fmt.Println("Sending", msg)
// 	err = gob.NewEncoder(c).Encode(msg)
// 	if err != nil {
// 		fmt.Println(err)
// 	}
// 	c.Close()
// }

// func main() {
// 	go server()
// 	go client()

// 	var input string
// 	fmt.Scanln(&input)
// }

// HTTP

// func hello(res http.ResponseWriter, req *http.Request) {
// 	res.Header().Set(
// 		"Content-Type",
// 		"text/html",
// 	)
// 	io.WriteString(
// 		res,
// 		`<DOCTYPE html>
//  		<html>
//  		<head>
//  		<title>Hello, World</title>
//  		</head>
//  		<body>
//  		Hello, World!
//  		</body>
//  		</html>`,
// 	)
// }

// func main() {
// 	http.HandleFunc("/hello", hello)
// 	http.ListenAndServe(":9000", nil)
// }

//RPC

// type Server struct{}

// func (this *Server) Negate(i int64, reply *int64) error {
// 	*reply = -i
// 	return nil
// }
// func server() {
// 	rpc.Register(new(Server))
// 	ln, err := net.Listen("tcp", ":9999")
// 	if err != nil {
// 		fmt.Println(err)
// 		return
// 	}
// 	for {
// 		c, err := ln.Accept()
// 		if err != nil {
// 			continue
// 		}
// 		go rpc.ServeConn(c)
// 	}
// }
// func client() {
// 	c, err := rpc.Dial("tcp", "127.0.0.1:9999")
// 	if err != nil {
// 		fmt.Println(err)
// 		return
// 	}
// 	var result int64
// 	err = c.Call("Server.Negate", int64(999), &result)
// 	if err != nil {
// 		fmt.Println(err)
// 	} else {
// 		fmt.Println("Server.Negate(999) =", result)
// 	}
// }
// func main() {
// 	go server()
// 	go client()
// var input string
// 	fmt.Scanln(&input)
// }

//Parsing Command-Line Arguments

// func main() {
// 	maxp := flag.Int("max", 6, "the max value")
// 	flag.Parse()
// 	fmt.Println(rand.Intn(*maxp))
// }

//Creating Packages

// func main() {
// 	xs := []float64{1, 2, 3, 4}
// 	avg := math.Average(xs)
// 	fmt.Println(avg)
// }

//Exercises

// 1. Why do we use packages?
// 2. What is the difference between an identifier that starts with a capital letter and
// one that doesn’t (e.g., Average versus average)?
// 3. What is a package alias? How do you make one?
// 4. We copied the average function from Chapter 6 to our new package. Create Min
// and Max functions that find the minimum and maximum values in a slice of
// float64s.
// 5. How would you document the functions you created in #4?

//1. We use packages because of code reusability, compile speed,
// and ease of use (finding, using code)

//2.Identifiers with a capital starting letter are accessible from other packages
//while the lowercase starting letter ones are not

//3.A name for the package that we use for when we import the package

//4.
// func Max(xs []float64) float64 {
// 	var max float64
// 	for i, x := range xs {
// 		if i == 0 || x > max {
// 			max = x
// 		}
// 	}
// 	return max
// }

// func Min(xs []float64) float64 {
// 	var min float64
// 	for i, x := range xs {
// 		if i == 0 || x < min {
// 			min = x
// 		}
// 	}
// 	return min
// }

// func main() {
// 	xs := []float64{13, 2.4, 123, 22, 8}
// 	fmt.Println("minimum is", Min(xs))
// 	fmt.Println("maximum is", Max(xs))
// }

//5. In go documentations is written in comments, and the documentation
//comment must start with the name of the thing being documented

//Max returns the largest value of the given slice of float64 values
//Max returns 0 if the slice is empty
// func Max(xs []float64) float64 {
// 	var max float64
// 	for i, x := range xs {
// 		if i == 0 || x > max {
// 			max = x
// 		}
// 	}
// 	return max
// }

//Min returns the smallest value of the given slice of float64 values
//Min returns 0 if the slice is empty
// func Min(xs []float64) float64 {
// 	var min float64
// 	for i, x := range xs {
// 		if i == 0 || x < min {
// 			min = x
// 		}
// 	}
// 	return min
// }

//Chapter 9 Excercises
// 1. Writing a good suite of tests is not always easy, but the process of writing tests
// often reveals more about a problem than you may at first realize. For example,
// with our Average function, what happens if you pass in an empty list
// ([]float64{})? How could the function be modified to return 0 in this case?

// 2. Write a series of tests for the Min and Max functions you wrote in the previous
//chapter.

//1.
// func Average(xs []float64) float64 {
// 	if len(xs) == 0 {
// 		return 0
// 	}
// 	total := float64(0)
// 	for _, x := range xs {
// 		total += x
// 	}

// 	return total / float64(len(xs))
// }

// 2.
// func Max(xs []float64) float64 {
// 	var max float64
// 	for i, x := range xs {
// 		if i == 0 || x > max {
// 			max = x
// 		}
// 	}
// 	return max
// }

// func Min(xs []float64) float64 {
// 	var min float64
// 	for i, x := range xs {
// 		if i == 0 || x < min {
// 			min = x
// 		}
// 	}
// 	return min
// }

// func main() {
// 	xs := []float64{13, 2.4, 123, 22, 8}
// 	fmt.Println("minimum is", Min(xs))
// 	fmt.Println("maximum is", Max(xs))
// }
// func TestMath(t *testing.T) {
// 	cases := []struct {
// 		xs       []float64
// 		max, min float64
// 	}{
// 		{
// 			xs:  []float64{3, 5, 2, 1, 7, 9},
// 			max: 9,
// 			min: 1,
// 		},
// 		{
// 			xs:  []float64{},
// 			max: 0,
// 			min: 0,
// 		},
// 	}
// 	for _, c := range cases {
// 		max := Max(c.xs)
// 		if max != c.max {
// 			t.Errorf("expected %f got %f", c.max, max)
// 		}
// 		min := Min(c.xs)
// 		if min != c.min {
// 			t.Errorf("expected %f got %f", c.min, min)
// 		}
// 	}
// }
