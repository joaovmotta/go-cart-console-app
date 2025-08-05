package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {

	products := make([]Product, 0)

	reader := bufio.NewReader(os.Stdin)

	for {

		fmt.Println("Welcome to X Store")
		fmt.Println("Select one option")
		fmt.Println()

		fmt.Println("(1) - Add new item")
		fmt.Println("(2) - List items")

		fmt.Println("(0) - exit")
		fmt.Println()

		option, _ := reader.ReadString('\n')
		option = strings.TrimSpace(option)

		switch option {

		case "1":
			addItem(reader, &products)
		case "2":
			listItems(products)
		case "0":
			return
		}
	}
}

type Product struct {
	Name  string
	Price float64
}

func listItems(products []Product) {

	fmt.Println("LISTING YOUR PRODUCTS")
	fmt.Println("_________________________________________")

	var total float64 = 0

	for _, product := range products {

		fmt.Printf("Item: %s | Price: %f\n", product.Name, product.Price)

		total += product.Price
	}

	fmt.Println("_________________________________________")
	fmt.Printf("TOTAL: %.2f\n", total)
	fmt.Println("_________________________________________")
}

func addItem(reader *bufio.Reader, products *[]Product) {

	fmt.Println("ADD NEW ITEM")
	fmt.Println("_________________________________________")

	fmt.Println("Product name")
	productName, _ := reader.ReadString('\n')
	productName = strings.TrimSpace(productName)

	fmt.Println("Product price")
	productPrice, _ := reader.ReadString('\n')
	productPrice = strings.TrimSpace(productPrice)

	floatPrice, err := strconv.ParseFloat(productPrice, 64)

	if err != nil {
		fmt.Println("Invalid price format.", floatPrice)
		return
	}

	product := Product{productName, floatPrice}

	*products = append(*products, product)

	fmt.Println("_________________________________________")
}
