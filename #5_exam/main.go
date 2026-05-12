//  second
// package main
// import (
// 		"fmt"
// 		"os"
// 		"bufio"
// 		"strings"
// 	)
// 	func main(){
// 			file, err := os.Open("logs.txt")
// 	if err != nil {
// 		fmt.Println("Find error with open file", err)
// 		return
// 	}
// 	defer file.Close()

// 	data := make(map[string]int)
// 	scanner := bufio.NewScanner(file)
// 	maxCount := 0
// 	maxType := ""

// 	for scanner.Scan(){
// 			word := strings.Fields(scanner.Text())
// 			data[word[0]]++
// 			if data[word[0]] > maxCount{
// 					maxCount = data[word[0]]
// 					maxType = word[0]
// 			}
// 		}
// 	for k, v := range data{
// 			fmt.Println("           ", k, ":", v)
// 		}
// 		fmt.Println("           ", "View the most often:", maxType, maxCount)
// 	}

// FIRST
// package main
// import (
// 	"fmt"
// 	"time"
// )

// type Order struct {
// 	ID        int
// 	Customer  string
// 	Products  []string
// 	Total     float64
// 	CreatedAt time.Time
//    }

// func Add (order Order, orders []Order)[]Order{
// 	orders = append(orders, order)
// 	return orders
// }

// func main (){
// 	orders := make([]Order, 0)
// 	order1 := Order{
// 		ID : 1,
// 		Customer : "Customer1",
// 		Products : []string{"phone", "notepad"},
// 		Total : 100,
// 		CreatedAt: time.Now(),
// 	}
// 	orders = Add(order1, orders)
// 	fmt.Println(orders)

// 	var (
// 		mostExpensive float64
// 		mostExpensiveID int
// 		totalSum float64
// 		customerName string
// 		customerOrderLength int
// 	)

// 	for _, order := range orders{
// 		totalSum += order.Total

// 		if mostExpensive < order.Total{
// 			mostExpensiveID = order.ID
// 		}

// 		lenght := len(order.Products)
// 		if customerOrderLength < lenght{
// 			customerOrderLength = lenght
// 			customerName = order.Customer
// 		}
// 	}

// 	fmt.Printf(`
// 	Самый дорогой заказ id: %d,
// 	Общая сумма всех заказов: %f,
// 	Клиент с самым большим заказом: %s,
// 	`, mostExpensiveID, totalSum, customerName)
// }

// CW
// package main

// import (
// 	"fmt"
// 	"strings"
// )

//	func main (){
//		var s string
//		fmt.Scan(&s)
//		text1 := strings.Split(s, "")
//		fmt.Println("text1", text1)
//		text2 := strings.Join(text1, "*")
//		fmt.Println(text2)
//	}
//
// SECOND
// package main

// import (
// 	"bufio"
// 	"fmt"
// 	"os"
// 	"time"
// )
// func WriteFile(){
// 	file, err := os.OpenFile(fileName, os.O_CREATE|os.O_WRONLY, 0644)
// 	if err != nil{
// 		fmt.Println(err)
// 		return
// 	}
// defer file.Close()
// wrtr := bufio.NewWriter(file)

// for _, v := range orders {
// 	wrtr.WriteString(fmt.Sprintf(
// 	"Order ID #%d\n Customer: %s\n Total sum : %2f\n Created: %s\n\n", 
// 	v.ID, v.Customer, v.Products, v.Total, v.CreatedAt.Format(time.UnixDate)))
// 	wrtr.Flush()
// }

// }



										//FIRST
// package main 
// import(
// 	"fmt"
// 	"time"
// )
// type Task struct {
// 	ID        int
// 	Title     string
// 	Status    string
// 	Priority  int
// 	AssignedTo string
// 	CreatedAt time.Time
// }
// func Add (task Task, tasks []Task) []Task{
// 	tasks = append(tasks, task)
// 	return tasks
// }
// func main(){
// 	tasks := make([]Task,0)
// 	task1 := Task {
// 		ID : 1,
// 		Title: "Reading",
// 		Status: "done",
// 		Priority: 10,
// 		AssignedTo: "Safina",
// 		CreatedAt: time.Now(),
		
// 	}

// 	tasks = Add (task1, tasks)
// 	fmt.Println(tasks)

// var (

// )

// }