// 請完成 swap 函式, 交換兩個變數的值

// 允許panic但必須是顯式調用
// 地址不允許改變
// 禁止修改 swap 類型標記

package main

import (
	"fmt"
	"reflect"
)

// 思路：因為swap是要在地址不允許改變的情況下交換數值，基本上可以確認傳入的數值一定要為pointer
// 傳值本身的話就會直接在函式內部建立一個新的poiner來存放了，所以首先要確認swap傳入的參數為pointer
// 此部分有google確認如何傳入參數數值為參數，參考了這篇文章[https://medium.com/@alandev9751210/reflect-go-%E8%AA%9E%E8%A8%80%E7%9A%84%E9%8F%A1%E5%AD%90-efaaf16f329d]
// 若是其中一項不為pointer則如說明直接panic掉，接下來利用reflect.Value的method來調換兩者的值
func swap[T any](a, b T) {
	reflectA := reflect.ValueOf(a)
	reflectB := reflect.ValueOf(b)

	if reflectA.Kind() != reflect.Pointer || reflectB.Kind() != reflect.Pointer {
		panic("傳入參數非pointer")
	}

	elemA := reflectA.Elem()
	elemB := reflectB.Elem()

	tmpElem := reflect.New(elemA.Type()).Elem()
	tmpElem.Set(elemA)
	elemA.Set(elemB)
	elemB.Set(tmpElem)
}

func main() {
	a := 10
	b := 20

	fmt.Printf("a = %d, &a = %p\n", a, &a)
	fmt.Printf("b = %d, &b = %p\n", b, &b)

	swap(&a, &b)

	fmt.Printf("a = %d, &a = %p\n", a, &a)
	fmt.Printf("b = %d, &b = %p\n", b, &b)
}
