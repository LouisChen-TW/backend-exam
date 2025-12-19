// 請完成 TrimAllStrings 函式, 移除字串頭尾空白字元
// 禁止修改 TrimAllStrings 類型標記

package main

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
)

// 思路: 這題同樣跟swap那題目一樣有搜尋reflect的用法，但可以看出的是要加上針對於link list跟遞迴函式的使用
// 首先因為函式本身接受任何類型的參數(且題目規定不能修改參數)，也無法單用參數來進行迴圈找出字串來修改
// 先在函式內部建立一個traverse函式來作為遞迴函式的使用，這函式接受一個reflect.Value作為參數，來判斷接收到的參數是否要做trim
// 但因為題目本身是link list，內部除了有string,int也有Next的Person指標，且一開始傳入的也是pointer，所以reflect出來的值這邊用Pointer來判斷
// 後續再用reflect.Struct來便利struct內每個field，最後再針對我們要處理的string來trim就好
// 過程中遇到的stack overflow，再重新看題目後發現有地方寫了a.Next = a; 這部分造成一直重複遍歷導致記憶體爆掉
// 最後才加上checked來判斷如果有確認過了的pointer就不再確認了

func TrimAllStrings(a any) {
	checked := make(map[uintptr]bool)

	var traverse func(v reflect.Value)
	traverse = func(v reflect.Value) {
		switch v.Kind() {
		case reflect.Pointer:
			ptr := v.Pointer()
			if ptr == 0 { // 代表為nil
				return
			}
			// 檢查是否已經確認過此指標，避免重複遍歷造成stack overflow
			if checked[v.Pointer()] {
				return
			}
			checked[v.Pointer()] = true
			traverse(v.Elem())
		case reflect.Struct:
			for i := 0; i < v.NumField(); i++ {
				traverse(v.Field(i))
			}
		case reflect.String:
			if v.CanSet() {
				v.SetString(strings.TrimSpace(v.String()))
			}
		}
	}
	traverse(reflect.ValueOf(a))
}

func main() {
	type Person struct {
		Name string
		Age  int
		Next *Person
	}

	a := &Person{
		Name: " name ",
		Age:  20,
		Next: &Person{
			Name: " name2 ",
			Age:  21,
			Next: &Person{
				Name: " name3 ",
				Age:  22,
			},
		},
	}

	TrimAllStrings(&a)

	m, _ := json.Marshal(a)

	fmt.Println(string(m))

	a.Next = a

	TrimAllStrings(&a)

	fmt.Println(a.Next.Next.Name == "name")
}
