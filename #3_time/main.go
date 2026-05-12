//1
// package main 
// import(
//     "fmt"
//     "time"
// )
// func main(){
//     //i thought that it'll be hard, but not
//     t := time.Now()

//     fmt.Println("Year: ", t.Year())
//     fmt.Println("Month: ", t.Month())
//     fmt.Println("Day: ", t.Day())
//     fmt.Println("Hour: ", t.Hour())
//     fmt.Println("Minutes: ", t.Minute())
// }

//2
// package main 
// import(
//     "fmt"
//     "time"
// )
// func main(){
//     t := time.Now()
    
//     r := t.Format("02.01.2006 15:04")
//     fmt.Println(r)
// }

//3
// package main 
// import(
//     "fmt"
//     "time"
// )
// func main(){
//     t := time.Now()

//     fmt.Println("Today is", t.Weekday())
// }
                                                        //ДОПОЛНИТЕЛЬНО

//4
// package main 
// import (
//     "fmt"
//     "time"
// )
// func main(){
//     t := time.Now()

//     var days int
//     fmt.Println("Введите дни: ")
//     fmt.Scan(&days)
//     fmt.Printf("Дата через %d дней: ", days)
//     newdate := t.AddDate(0, 0, days)//тут меня слегка исправили
//     r := newdate.Format("02.01.2006")
//     fmt.Println(r)
// }

//5
// package main
// import(
//     "fmt"
//     "time"
// )
// func main(){
//     birthday := time.Date(2005, 8, 11, 0, 0, 0, 0, time.UTC)
//     now := time.Now()
//     diff := now.Sub(birthday)
//     r := diff.Hours()/24
//     fmt.Println(int(r))
// }

//6
