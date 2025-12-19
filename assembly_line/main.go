// 請模擬流水線, 五個員工處理三種物品

// 三種物品數量各十件
// 三種物品處理時間需不一樣
// 物品的處理順序請隨機打亂
// 物品處理需透過 interface 來傳遞
// 每個員工一次只能處理一種物品
// 開始以及結束處理都需要打印紀錄
// 統計總處理時間, 及每個員工處理了多少物品
package main

import (
	"log"
	"math/rand"
	"sync"
	"time"
)

type Employee struct {
	ID    int
	Count int
}

func (e *Employee) Work(wg *sync.WaitGroup, items <-chan Item) {
	defer wg.Done()

	for item := range items {
		log.Printf("員工 %d: 開始處理 %s\n", e.ID, item.Name())
		item.Process()
		log.Printf("員工 %d: 處理結束 %s\n", e.ID, item.Name())
		e.Count++
	}
}

type Item1 struct{}

func (i *Item1) Process() {
	time.Sleep(100 * time.Millisecond)
}

func (i *Item1) Name() string {
	return "Item1"
}

type Item2 struct{}

func (i *Item2) Process() {
	time.Sleep(500 * time.Millisecond)
}

func (i *Item2) Name() string {
	return "Item2"
}

type Item3 struct{}

func (i *Item3) Process() {
	time.Sleep(2 * time.Second)
}

func (i *Item3) Name() string {
	return "Item3"
}

type Item interface {
	// Process 這是一個耗時操作
	Process()
	Name() string
}

var (
	itemQueue = make(chan Item, 30)
)

func main() {
	// 1. 準備三種物品數量各十件
	var items []Item
	for range 10 {
		items = append(items, &Item1{}, &Item2{}, &Item3{})
	}

	// 2. 用內建函式隨機打亂物品排序
	rand.Shuffle(len(items), func(i, j int) {
		items[i], items[j] = items[j], items[i]
	})

	// 3. 放入等待通道
	for _, item := range items {
		itemQueue <- item
	}
	close(itemQueue)

	// 4. 啟動員工
	var wg sync.WaitGroup
	employees := make([]*Employee, 5)
	startTime := time.Now()

	for i := range 5 {
		employees[i] = &Employee{ID: i + 1}
		wg.Add(1)
		go employees[i].Work(&wg, itemQueue)
	}

	// 5. 等待完成
	wg.Wait()
	totalTime := time.Since(startTime)

	// 6. 統計輸出
	log.Printf("總處理時間: %v\n", totalTime)
	for _, e := range employees {
		log.Printf("員工 %d 處理了 %d 個物品\n", e.ID, e.Count)
	}
}
