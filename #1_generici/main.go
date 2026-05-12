/*
package main 
import "fmt"

func sum[V int64 | float64](numbers []V) V {
	var sum V
	for _, num := range numbers {
		sum += num
	}

	return sum
}

func showSum(){
	floats := []float64{1.0, 2.0, 3.0}
	ints := []int64{1,2,3}
	//wrongFloats := []interface{} {"string", struct{}{}, true}

	fmt.Println((sum(floats)))
	fmt.Println((sum(ints)))
	//fmt.Println(sum(wrongFloats))
}

func showContains(){
	type Person struct{
		name string
		age int64
		JobTitle string
	}
}

ints := []int64{1, 2, 3, 4, 5}
fmt.Println( a...: "int:", contains(int, searchEl: 4))

type comperable interface{comparable}

func contains[T comparable](elements []T, searchEl T)bool{
	for _, el := range elements{
		if searchEl == el : true
	}
	return false
}
*/

/*
package main 
import "fmt"

func Last[T any](items []T) (T, bool){
	if len(items) == 0{
		var zero T//создать переменную мне подсказали но я поняла в чем суть
		return zero, false
	}
	return items[len(items)-1], true
}

func main (){
	exampleOne := []T{}
	//exampleOne := []int64 {1, 2, 3}
	exampleTwo := []string{"one", "two", "three"}
	fmt.Println(Last(exampleOne))
	fmt.Println(Last(exampleTwo))
}
*/


//2
/*
package main 
import "fmt"

func Reverse[T any](items []T)[]T{
	NewSlice := []T{}//я написала сначала any, ии меня исправил 
	for i := len(items)-1; i>=0;  i--{//вначале запуталась с какого индекса начать и куда двигаться
		NewSlice = append(NewSlice, items[i])//items[i] мне подсказали у меня вообще тут ошибка была
	} 
	return NewSlice
}
func main(){
	example := []int{1, 2, 3, 4}
	fmt.Println(Reverse(example))//сама
}
*/

//3
/*
package main 
import "fmt"

func Unique[T comparable](items []T) []T{
	result := []T{}
	seen := make(map[T]bool)
	for _, el := range items{
		if !seen[el] {//много исправляля с ии
			result = append(result, el)
			seen[el] = true
		}else{
			continue
		}
	}
	return result
}

func main(){
	ex := []int{1, 2, 2, 3, 3}
	fmt.Println(Unique(ex))
}
*/

//4
/*
package main 
import "fmt"

func CountValues[T comparable](items []T) map[T]int{
	ourMap := make(map[T]int)
	for _, el := range items{
		ourMap[el]++//there were mistake
	}
	return ourMap
} 

func main(){
	ex := []string{"go", "go", "java", "c++"}
	fmt.Println(CountValues(ex))
}*/

//5
/*
package main 
import "fmt"

func Merge[T any](a, b []T) []T{
	ourSlice := []T{}
	for _, do := range a{
		ourSlice = append(ourSlice, do)
	}
	for _, do := range b{
		ourSlice = append(ourSlice, do)
	}
	return ourSlice
}

func main (){
	one := []int{1, 2}
	two := []int{3, 4}
	fmt.Println(Merge(one, two))
}
	*/

//6
/*
package main
import "fmt"

func Map[T any, R any](items []T, fn func(T) R) []R{
	newSlice := []R{}
	for _, el := range items{
		newSlice = append(newSlice, fn(el))
	}
	return newSlice
}

func main(){
	nums := []int{1, 2, 3}

	res := Map(nums, func(n int) string {
		return fmt.Sprintf("number: %d", n)//на сколько я поняла спринтф возвращает строку
	})
	fmt.Println(res)//все что выше додумалась написать сама, на этой строке была ошибка исправила
}*/

//7

package main 
import "fmt"

type Stack[T any] struct {
    items []T
}

func (s *Stack[T]) Push(value T){
	s.items = append(s.items, value)
}

func (s *Stack[T]) Pop() (T, bool){
	if len(s.items) == 0{
		var zero T
		return zero, false
	}

	last := len(s.items)-1
	value := s.items[last]

	s.items =  s.items[:last]
		//тут залипла, помогли
	return value, true
}

func (s *Stack[T]) IsEmpty() bool{
	if len(s.items) == 0{
		return true
	}
	return false
}

func main(){
	//писала не сама
	//я не могу вызывать метод, даже свой написанный
	s := Stack[int]{}
	s.Push(1)
	s.Push(2)
	
	v, ok := s.Pop()
	empty := s.IsEmpty()

	fmt.Println(v, ok)
	fmt.Println(empty)
}