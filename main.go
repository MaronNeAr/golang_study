package main

import (
	"fmt"
	"golang_study/pkg"
	"golang_study/pkg/sub_pkg"
	"time"
)

const (
	BEIJING   = "北京"
	SHANGHAI  = "上海"
	HONG_KONG = "香港"
	SINGAPORE = "新加坡"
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

func main() {
	// 1.for循环 + go routine
	for i := 0; i < 5; i++ {
		go routine(i)
	}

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

	fmt.Println("HONG KONG：", HONG_KONG)
	fmt.Println("SINGAPORE：", SINGAPORE)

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
	slice1 = make([]int, 3, 5)
	fmt.Println("slice1=", slice1)
	fmt.Println("切片长度：", len(slice1))
	fmt.Println("切片容量：", cap(slice1))
	slice2 := []int{1, 2, 3, 4, 5}
	fmt.Println("slice2=", slice2)
	slice3 := append(slice2, 6, 7, 8)
	fmt.Println("slice3=", slice3)

	time.Sleep(time.Second)
}
