// //first
// package main
// import (
// 	"fmt"
// 	"errors"
// )

// type Delivery interface {
// 	Calculate(weight float64) (float64, error)
// }

// type CarDelivery struct{}
// type AirDelivery struct{}
// type ExpressDelivery struct{}

// func (c CarDelivery) Calculate(weight float64)(float64, error){
// 	price := weight * 10
// 	return price, nil
// }

// func (a AirDelivery) Calculate(weight float64)(float64, error){
// 	price := weight * 25
// 	if price < 100{
// 		price = 100
// 	}
// 	return price, nil
// }

// func (e ExpressDelivery)Calculate(weight float64)(float64, error){
// 	if weight > 10{
// 		return 0, errors.New("Максимальный вес 10 кг")
// 	}
// 	price := weight * 40
// 	return price, nil
// }

// func CalculateAll(deliveries []Delivery, weight float64) ([]float64, []error){
// 	prices := []float64{}
// 	errs := []error{}
// 	for _, d := range deliveries{
// 		price, err := d.Calculate(weight)
// 		if err == nil{
// 			prices = append(prices, price)
// 		}else{
// 			errs = append(errs, err)
// 		}
// 	}
// 	return prices, errs
// }

// func main(){
// 	deliveries := []Delivery{
// 		CarDelivery{},
// 		AirDelivery{},
// 		ExpressDelivery{},
// 	}
// 	prices, errs := CalculateAll(deliveries,5)
// 	//вывести по отдельности ответы
// 	fmt.Println(prices)
// 	fmt.Println(errs)

// }

// second
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Reader interface {
	Read(path string) ([]string, error)
}

type TxtReader struct{}
type CSVReader struct{}

func (t TxtReader)Read(path string)([]string, error){
	ourSlice := []string{}
	file, err := os.Open(path)
	if err != nil{
		fmt.Println("Find error with open file")
		return nil, err
	}
	defer file.Close()

	scan := bufio.NewScanner(file)
	for scan.Scan(){
		ourSlice = append(ourSlice, scan.Text())
	}
	return ourSlice, nil
}

func (c CSVReader)Read(path string)([]string, error){
	ourSlice := []string{}
	file, err := os.Open(path)
	if err != nil{
		fmt.Println("Find error with open file")
		return nil, err
	}
	defer file.Close()

	scan := bufio.NewScanner(file)
	text1 := strings.Split(scan.Text(), ",")
	
	for _, v := range text1{
		ourSlice = append(ourSlice, v)	
	}
	return ourSlice, nil
}

func ReadAll(readers []Reader, path string) [][]string{
	result := [][]string{}
	for _, r := range readers{
		data, err := r.Read(path)
		if err == nil{
			result = append(result, data)
		}
	}
	return result
}

func main(){
	readers := []Reader{
		TxtReader{},
		CSVReader{},
	}

	result := ReadAll(readers, "text.txt")
	fmt.Println(result)
}