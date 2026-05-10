package main

import (
	"encoding/json"
	"fmt"
	"golang_study/pkg"
	"golang_study/pkg/sub_pkg"
	"math/rand"
	"reflect"
	"time"
)

const (
	Beijing   = "北京"
	Shanghai  = "上海"
	HongKong  = "香港"
	Singapore = "新加坡"
)

// go routine
func routine(x int) {
	fmt.Println("go routine ", x, "...")
}

// 多返回值
func multiReturn() (*int, *int) {
	x, y := 1, 2
	return &x, &y
}

// defer
func defer1() {
	fmt.Println("defer1...")
}

func defer2() {
	fmt.Println("defer2...")
}

func defer3() {
	fmt.Println("defer3...")
}

// type alias
type myInt = int

// Person struct
type Person struct {
	Name   string `json:"name"`
	Age    int    `json:"age"`
	Gender string `json:"gender"`
}

// SayHello method
func (p *Person) SayHello() {
	if p == nil {
		fmt.Println("p == nil")
		return
	}

	fmt.Println("person=", p)
	fmt.Println("你好，我是", p.Name, "，我今年", p.Age, "岁，我是", p.Gender)
}

// SetInfo method
func (p *Person) SetInfo(name string, age int, gender string) {
	if p == nil {
		fmt.Println("p == nil")
		return
	}
	p.Name = name
	p.Age = age
	p.Gender = gender
}

// Student Inheritance
type Student struct {
	Person
	Grade int `json:"grade"`
}

// SayHello method
func (s *Student) SayHello() {
	if s == nil {
		fmt.Println("s == nil")
		return
	}
	fmt.Println("student=", s)
	fmt.Println("你好，我是", s.Name, "，我今年", s.Age, "岁，我是", s.Gender, "，我在第", s.Grade, "年级")
}

// AnimalIF Interface
type AnimalIF interface {
	Sleep()
	GetType() string
}

// Cat struct
type Cat struct {
	Name string
}

// Sleep method
func (c *Cat) Sleep() {
	fmt.Println(c.GetType(), " ", c.Name, " is sleeping")
}

// GetType method
func (c *Cat) GetType() string {
	return "Cat"
}

// Dog struct
type Dog struct {
	Name string
}

// Sleep method
func (d *Dog) Sleep() {
	fmt.Println(d.GetType(), " ", d.Name, " is sleeping")
}

// GetType method
func (d *Dog) GetType() string {
	return "Dog"
}

// 展示动物信息
func showAnimal(a AnimalIF) {
	a.Sleep()
	fmt.Println("动物类型：", a.GetType())
}

// Interface{}作为入参
func myFunc(arg interface{}) {
	fmt.Println("myFunc arg=", arg)

	value, ok := arg.(string)
	if !ok {
		fmt.Println("arg is not string")
	} else {
		fmt.Println(value)
	}
}

// reflect
func reflectFunc(input interface{}) {
	fmt.Println("reflectFunc input=", input)

	inputType := reflect.TypeOf(input)
	fmt.Println("reflectFunc inputType=", inputType)
	inputValue := reflect.ValueOf(input)
	fmt.Println("reflectFunc inputValue=", inputValue)

	// 遍历结构体字段
	for i := 0; i < inputValue.NumField(); i++ {
		field := inputValue.Field(i)
		value := field.Interface()
		fmt.Println("reflectFunc field=", field, "value=", value)
	}

	// 遍历结构体方法
	for i := 0; i < inputValue.NumMethod(); i++ {
		method := inputType.Method(i)
		fmt.Println("reflectFunc name=", method.Name, "type=", method.Type)
	}
}

func main() {
	// 1.go routine
	for i := 0; i < 5; i++ {
		go routine(i)
	}

	go func(x int, y int) {
		fmt.Println("x=", x, "y=", y)
		fmt.Println("这是一个匿名函数...", x+y)
	}(10, 20)

	// 2.变量声明
	var a int
	fmt.Println(a)
	fmt.Printf("type of a: %T\n", a)

	var b int8 = 100
	fmt.Println(b)
	fmt.Printf("type of b: %T\n", b)

	var c = 200
	fmt.Println(c)
	fmt.Printf("type of c: %T\n", c)

	d := 3.14
	fmt.Println(d)
	fmt.Printf("type of d: %T\n", d)

	fmt.Println("Beijing：", Beijing)
	fmt.Println("Shanghai：", Shanghai)
	fmt.Println("HongKong：", HongKong)
	fmt.Println("Singapore：", Singapore)

	// 3.多返回值
	r1, r2 := multiReturn()
	fmt.Println("多返回值：", *r1, *r2)
	fmt.Println("多返回值地址：", r1, r2)
	fmt.Println("多返回值引用：", &r1, &r2)

	// 4.包引入
	pkg.Test()
	sub_pkg.Test()

	// 5.defer
	defer defer1()
	defer defer2()
	defer defer3()

	// 6.固定长度的数组
	var arr1 [3]int
	fmt.Println(arr1)
	var arr2 = [8]int{3, 1, 4, 1, 5, 9, 2, 6}
	fmt.Println(arr2)
	var arr3 = []int{1, 2, 3, 4, 5}
	fmt.Println(arr3)

	// 7.for-each
	for i, v := range arr2 {
		fmt.Println("index=", i, "value=", v)
	}

	// 8.切片
	var slice1 []int
	if slice1 == nil {
		fmt.Println("slice1 == nil")
	}
	slice1 = make([]int, 3, 5)
	fmt.Println("slice1=", slice1)
	fmt.Println("切片长度：", len(slice1))
	fmt.Println("切片容量：", cap(slice1))
	slice2 := []int{1, 2, 3, 4, 5}
	fmt.Println("slice2=", slice2)
	slice3 := append(slice2, 6, 7, 8)
	fmt.Println("slice3=", slice3)
	slice4 := slice3[1:4]
	fmt.Println("slice4=", slice4)

	// 9.map
	var map1 map[string]int
	if map1 == nil {
		fmt.Println("map1 == nil")
	}
	map1 = make(map[string]int, 5)
	fmt.Println("map1=", map1)
	map1["a"] = 1
	fmt.Println("map1=", map1)
	map1["b"] = 2
	fmt.Println("map1=", map1)
	fmt.Println("映射长度：", len(map1))
	map2 := map[string]int{"c": 3, "d": 4, "e": 5}
	fmt.Println("map2=", map2)
	for k, v := range map2 {
		fmt.Println("key=", k, "value=", v)
	}

	// 10.type alias
	var num myInt
	num = 100
	fmt.Println(num)
	fmt.Printf("type of num: %T\n", num)

	// 11.struct
	var p Person
	p.Name = "张三"
	p.Age = 20
	p.Gender = "男"
	fmt.Println(p)
	p.SayHello()
	p.SetInfo("李四", 25, "女")
	p.SayHello()

	// 12.Inheritance
	var s Student
	s.Name = "王五"
	s.Age = 18
	s.Gender = "男"
	s.Grade = 3
	fmt.Println(s)
	s.SayHello()
	s = Student{
		Person: Person{
			Name:   "赵六",
			Age:    20,
			Gender: "男",
		},
		Grade: 4,
	}
	fmt.Println(s)
	s.SayHello()

	// 13.Multiple Inheritance
	var cat AnimalIF
	var dog AnimalIF
	cat = &Cat{
		Name: "小白",
	}
	dog = &Dog{
		Name: "小黑",
	}
	cat.Sleep()
	fmt.Println(cat.GetType())
	showAnimal(cat)
	showAnimal(dog)

	// 14.Interface{}作为入参
	myFunc("hello")
	myFunc(100)

	// 15.类型断言
	var variable = "hello"
	var allType interface{}
	allType = variable
	hello, _ := allType.(string)
	integer, _ := allType.(int)
	fmt.Println(hello)
	fmt.Println(integer)

	// 16.reflect
	reflectFunc(p)

	// 17.json
	jsonStr, _ := json.Marshal(s)
	fmt.Println(string(jsonStr))

	// 18.channel
	ch := make(chan int, 5)
	for i := 0; i < 5; i++ {
		go func(i int) {
			ch <- i
			time.Sleep(time.Second * time.Duration(rand.Intn(5)))
		}(i)
	}

	// 19.select
	select {
	case num1 := <-ch:
		fmt.Println("channel num1=", num1)
	case num2 := <-ch:
		fmt.Println("channel num2=", num2)
	}

	//fmt.Println("channel num1=", <-ch)
	//fmt.Println("channel num2=", <-ch)
	fmt.Println("channel num3=", <-ch)
	fmt.Println("channel num4=", <-ch)
	fmt.Println("channel num5=", <-ch)

	//cnt := 0
	//for range ch {
	//	cnt++
	//	fmt.Println("channel num=", <-ch, "cnt=", cnt)
	//}

	// 20.channel 通信
	ch = make(chan int, 3)
	fmt.Println("-----------------")

	go func() {
		defer close(ch)

		for i := 0; i < 5; i++ {
			ch <- i
			fmt.Println("子go程正在运行，发送的元素=", i)
		}
	}()

	time.Sleep(time.Second * 2)

	for i := 0; i < 5; i++ {
		fmt.Println("pre: len=", len(ch), "cap(ch)=", cap(ch))
		fmt.Println("channel num", i, "=", <-ch)
		fmt.Println("post: len=", len(ch), "cap(ch)=", cap(ch))
		fmt.Println("-----------------")
	}

	time.Sleep(time.Millisecond * 1000)
}
