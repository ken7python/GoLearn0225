package main

import "fmt"

// func inc(x *int) { *x++ }
//func inc(x *int) { *x = *x + 1 }
//
//type User struct {
//	Name string
//	Age  int
//}
//
//func (u User) Hello() string { // 値レシーバ
//	return "Hi " + u.Name
//}
//func (u *User) Birthday() { // ポインタレシーバ
//	u.Age++
//}
//
//func div(a int, b int) (int, error) {
//	if b == 0 {
//		return 0, fmt.Errorf("divide by zero")
//	}
//	return a / b, nil
//}

//	type Reader interface {
//		Read(p []byte) (n int, err error)
//	}
type Greeter interface {
	Greet() string
}

type User struct{ Name string }

func (u User) Greet() string { return "Hi " + u.Name }

func say(g Greeter) {
	fmt.Println(g.Greet())
}

func main() {
	//var a int = 10
	//b := 20

	//s := []int{1, 2, 3}
	//s = append(s, 4)
	//t := make([]int, 0, 16)

	//v := 10
	//inc(&v)

	//u := User{Name: "Ken", Age: 16}
	//fmt.Println(u.Hello())
	//fmt.Println("Before :", u.Age)
	//
	//u.Birthday()
	//fmt.Println("After :", u.Age)
	//
	//(&u).Birthday()
	//fmt.Println("After2:", u.Age)
	//
	//for (&u).Age < 100 {
	//	(&u).Birthday()
	//}
	//fmt.Println("After3:", (&u).Age)
	//
	//q, err := div(64, 0)
	//if err != nil {
	//	/* handle */
	//}
	//fmt.Println(q, err)

	//var x int
	//var err error
	//if x, err = div(8, 0); err != nil {
	//	fmt.Println(err)
	//}
	//fmt.Println(x)

	say(User{Name: "Ken"})
}
