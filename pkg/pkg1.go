package pkg

import (
	"fmt"
	"golang_study/pkg/sub_pkg"
)

func init() {
	fmt.Println("package init...")
	sub_pkg.Test()
}

func Test() {
	fmt.Println("package test...")
}
