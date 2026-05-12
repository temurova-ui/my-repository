/*package main

import (
	"bufio"
	"fmt"
	"os"
)

func main(){
	file, err := os.Open("newFile.txt")
	if err != nil {
		fmt.Println("Find error while open file", err)
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	var data [] string
	for scanner.Scan(){
		data = append(data, scanner.Text())
	}

	for i := len(data)-1; i >= 0; i--{
		fmt.Println(data[i])
	}
}*/

//1
// package main
// import (
// 	"bufio"
// 	"fmt"
// 	"os"
// )
// func main(){
// 	file, obj := os.Open("newFile.txt")
// 	if obj != nil{
// 		fmt.Println("Find error with open file", obj)
// 	}
// 	defer file.Close()

// 	scanner := bufio.NewScanner(file)
// 	count := 0

// 	for scanner.Scan(){
// 		count++
// 	}
// 	fmt.Println("Kolichestvo strok", count)
// }

//2
// package main

// import (
// 	"fmt"
// 	"os"
// 	"strings"
// )

// func main(){
// 	file, sub := os.ReadFile("newFile.txt")
// 	if sub != nil{
// 		fmt.Println("Find error with open file", sub)
// 		return
// 	}

// 	text := string(file)
// 	words := strings.Fields(text)

// 	fmt.Println("Kolichestvo slov:", len(words))
// }

//3
// package main
// import(
// 	"fmt"
// 	"os"

// )
// func main(){
// 	file, err := os.OpenFile("users.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
// 	//забыла про дополнительные аргументы
// 	if err != nil{
// 		fmt.Println("Find error with open file")
// 		return
// 	}
// 	defer file.Close()

// 	for {

// 	var a string
// 	fmt.Scan(&a)
// 	if a == "exit"{
// 		break
// 	}
// 	_, err = file.WriteString(a + "\n")//\n подсказали, щстальное сама
// 	if err != nil{
// 		fmt.Println("Find error with writing in file", err)
// 		return
// 	}
// 	fmt.Println("Данные успешно записаны в файл")
// }
// }

//4

// package main
// import (
// 	"fmt"
// 	"os"
// 	"strings"
// )
// func main(){
// 	file, err := os.ReadFile("users.txt")
// 	if err != nil{
// 		fmt.Println("Find error with read file", err)
// 		return
// 	}

// 	var word string
// 	fmt.Scan(&word)

// 	text := string(file)//тут чутка помогли

// 	res := strings.Contains(text, word)//подсказали что нужно куда-то сохранять данные
// 	if res == true{
// 		fmt.Println("Find")
// 	}else{
// 		fmt.Println("Didn't find")
// 	}
// }

// 5
// package main

// import (
// 	"fmt"
// 	"os"
// )
// func main(){
// 	var login, password string
// 	fmt.Scan(&login)
// 	if len(login) == 0{
// 		fmt.Println("Login is empty")
// 		return
// 	}
	
// 	fmt.Scan(&password)
// 	if len(password) < 6{
// 		fmt.Println("Password is not enough")
// 		return
// 	}

// 	file, err := os.OpenFile("logs.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
// 	if err != nil{
// 		fmt.Println("Find error with open file", err)
// 		return
// 	}
// 	defer file.Close()

// 	file.WriteString("User registered: " + login + "\n")
// 	fmt.Println("Вы успешно зарегистрированны")
// }

//6
