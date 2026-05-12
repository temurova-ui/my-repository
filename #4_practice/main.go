// package main 
// import (
// 	"fmt"
// )
// func Contains[T comparable](items []T, value T) bool{
// 	for _, s := range items{
// 		if s == value{
// 			return true
// 		}
// 	}
// 	return false
// }
// func main(){
// 	a := []string{"go", "java"}
// 	b := "python"
// 	fmt.Println(Contains(a, b))
// }

//2
// package main 
// import "fmt"

// type Number interface{
// 	int|float64
// }

// func Min[T Number] (a, b T) T{
// 	if b < a{
// 		return b
// 	}
// 	return a
// }
// func main(){
// 	a := 10.5
// 	b := 15.0
// 	fmt.Println(Min(a, b))
// }

//3
package main 
import(
	"fmt"
	"bufio"
	"os"
	"strconv"
	"strings"
)
func main(){
	file, err := os.Open("grades.txt")
	if err != nil{
		fmt.Println("We coudn't open file", err)
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	data := make(map[string]int)

	for scanner.Scan(){
		line := scanner.Text()
		gradesInfo := strings.Fields(line)
		if len(gradesInfo) != 2{
			continue
		}

		name := gradesInfo[0]

		grade,err := strconv.Atoi(gradesInfo[1])
		if err != nil{
			fmt.Println("Oshibka vo vremya parsinga was in number", err)
			continue
		}

		data[name] = grade
	}

		if len(data) == 0{
			fmt.Println("Netu zapisi")
			return
		}

		for key,value := range data{
			if value >= 60{
				fmt.Printf(`
Name: %s,
Grade: %d,
				`, key, value)
			}
		}

}
