package main

import (
	"bufio"
	"fmt"
	"mid/mymap"
	unionfind "mid/union-find"
	"os"
	"strings"
)

var UF = unionfind.NewUF()
var CityMap = mymap.NewCityMap()

func RunMap() {

	fmt.Println("Welcome to map creation\nHere you can add some destination and make roads between them\nAnd check if you can go from point A to B")

	fmt.Println(strings.Repeat("=", 50))
	// fmt.Println("to start enter number 1")
	// var n int
	// fmt.Scan(&n)

	for {
		fmt.Println()
		fmt.Println(strings.Repeat("=", 50))
		fmt.Println("1: Add place to the map")
		fmt.Println("2: Add the road from A to B")
		fmt.Println("3: See what parampeters you can include to the city")
		fmt.Println("4: Edit City paramters")
		fmt.Println("5: See city params")
		fmt.Println("6: Check if you can from A to B city")
		fmt.Println("7: See city list")
		fmt.Println()
		fmt.Println("0: End operations")
		fmt.Println(strings.Repeat("=", 50))
		fmt.Println()

		fmt.Println("0: End operations")

		var n int
		_, err := fmt.Scan(&n)
		if err != nil {
			fmt.Println("Please enter a number")
			var wrongInput string
			fmt.Scan(&wrongInput)
		}
		switch n {
		case 1:
			fmt.Println()
			fmt.Println("How many cities do you want to add?")
			var n int
			_, err := fmt.Scan(&n)
			if err != nil {
				fmt.Println("Please enter a number")
				var wrongInput string
				fmt.Scan(&wrongInput)
				continue
			}

			for range n {
				fmt.Print("Enter city name: ")
				var s string
				fmt.Scan(&s)

				err := CityMap.AddCity(s)
				if err != nil {
					fmt.Println("This city already added")
					continue
				}
			}
		case 2:
			fmt.Println()
			var c1, c2 string
			fmt.Print("Enter the first city name: ")
			fmt.Scan(&c1)
			fmt.Print("Enter the second city name: ")
			fmt.Scan(&c2)
			id1, err := CityMap.GetCityID(c1)
			if err != nil {
				fmt.Println("First city not found")
				continue
			}
			id2, err := CityMap.GetCityID(c2)
			if err != nil {
				fmt.Println("Second city not found")
			}
			UF.Union(id1, id2)
		case 3:
			fmt.Println()
			fmt.Println("Params of city:\nID --> int\nName --> string\nPopulation --> int\nGreatPlaces --> string")
		case 4:
			fmt.Println()
			fmt.Print("What city do you want to change: ")
			var str string
			fmt.Scan(&str)
			// id, err := CityMap.GetCityID(str)
			// if err != nil {
			// 	fmt.Println("City not found")
			// 	continue
			// }
			fmt.Print("New name: ")
			var s string
			fmt.Scan(&s)
			city := CityMap.Cities[str]
			city.Name = s
			var pop int
			fmt.Scanln(&n)
			city.Population = pop
			var gplaces string
			reader := bufio.NewReader(os.Stdin)
			gplaces, _ = reader.ReadString('\n')
			gplaces = strings.TrimSpace(gplaces)

			city.GreatPlaces = strings.Fields(gplaces)

			CityMap.Cities[s] = city
			delete(CityMap.Cities, str)

		case 5:
			fmt.Println()
			var s string
			fmt.Scan(&s)
			fmt.Printf("City ID: %d\nCity name: %s\nCity population: %d\nCity great places: %v\n", CityMap.Cities[s].ID, CityMap.Cities[s].Name, CityMap.Cities[s].Population, CityMap.Cities[s].GreatPlaces)
		case 6:
			fmt.Println()
			var c1, c2 string
			fmt.Print("Enter the first city name: ")
			fmt.Scan(&c1)
			id1, err := CityMap.GetCityID(c1)
			if err != nil {
				fmt.Println("First city not found")
				continue
			}
			fmt.Print("Enter the second city name: ")
			fmt.Scan(&c2)
			id2, err := CityMap.GetCityID(c2)
			if err != nil {
				fmt.Println("Second city not found")
			}
			ok := UF.Connected(id1, id2)
			if ok {
				fmt.Printf("Yes, %s and %s are connected\n", c1, c2)
			} else {
				fmt.Printf("No, %s and %s are not connected\n", c1, c2)
			}
		case 7:
			fmt.Println()
			cities := CityMap.CityList()
			if len(cities) == 0 {
				fmt.Println("City list is empty")
				continue
			}
			for i, val := range cities {
				fmt.Println(i+1, val)
			}
		case 0:
			return
		default:
			fmt.Println("This option is not valid")

		}
	}

}
