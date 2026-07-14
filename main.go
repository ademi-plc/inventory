package main

import (
	"bufio" // для чтения строк с клавиатуры
	"encoding/json" // для работы с JSON (чтение и запись файла)
	"fmt" // для вывода в консоль
	"os" // для работы с файловой системой
	"strings" // для работы со строками - разбиение, удаление пробелов, сравнение
	"sort" // для сортировки, понадобится в команде top
	"strconv" // для преобразования строк в числа
)

// создаем новый тип данных Product
type Product struct {
	Name     string  `json:"name"`
	Quantity int     `json:"quantity"`
	Price    float64 `json:"price"`
}

var products []Product // глобальное хранилище товаров

// сгружаем данные из storage.json
func loadData() {
	file, err := os.ReadFile("storage.json")
	if err != nil {
		return // если файла нет начинаем с пустого списка
	}
	err = json.Unmarshal(file, &products)
	if err != nil {
		fmt.Println("Ошибка чтения JSON:", err)
	}
}

// сохранение данных в storage.json
func saveData() {
	data, err := json.MarshalIndent(products, "", "  ")
	if err != nil {
		fmt.Println("Ошибка сохранения JSON:", err)
		return
	}
	err = os.WriteFile("storage.json", data, 0644)
	if err != nil {
		fmt.Println("Ошибка записи файла:", err)
	}
}

func main() {
	loadData()
	fmt.Println("Консольный инвентаризатор склада")
	fmt.Println("Введите команду (add, list, delete, update, total, top, exit)")
	
	scanner := bufio.NewScanner(os.Stdin)

	for scanner.Scan() {
		input := strings.TrimSpace(scanner.Text())
		if input == "" {
			continue
		}
		
		parts := strings.Fields(input)
		cmd := parts[0]
		
		switch cmd {
		
		case "exit":
			saveData()
			fmt.Println("Выход...")
			return

		case "list":
			if len(products) == 0 {
				fmt.Println("Склад пуст")
				continue
			}
			fmt.Printf("%-15s %-8s %-8s\n", "Название", "Кол-во", "Цена")
			fmt.Println(strings.Repeat("-", 35))
			for _, p := range products {
				fmt.Printf("%-15s %-8d %-8.2f\n", p.Name, p.Quantity, p.Price)
			}
		
		case "add":
			if len(parts) < 4 {
				fmt.Println("Использование: add \"название\" количество цена")
				continue
			}

			name := parts[1]
			quantity, err := strconv.Atoi(parts[2])
			if err != nil || quantity < 0 {
				fmt.Println("Ошибка: количество должно быть целым положительным числом")
				continue
			}

			price, err := strconv.ParseFloat(parts[3], 64)
			if err != nil || price < 0 {
				fmt.Println("Ошибка: цена должна быть положительным числом")
				continue
			}

			products = append(products, Product{
				Name:     name,
				Quantity: quantity,
				Price:    price,
			})
			fmt.Printf("Товар \"%s\" добавлен.\n", name)
		
		case "delete":
			if len(parts) < 2 {
				fmt.Println("Использование: delete \"название\"")
				continue
			}

			name := parts[1]
			found := false
			for i, p := range products {
				if strings.EqualFold(p.Name, name) {
					products = append(products[:i], products[i+1:]...)
					found = true
					fmt.Printf("Товар \"%s\" удален.\n", name)
					break
				}
			}
			if !found {
				fmt.Printf("Товар \"%s\" не найден.\n", name)
			}
		
		case "update":
			if len(parts) < 3 {
				fmt.Println("Использование: update \"название\" новое_количество")
				continue
			}

			name := parts[1]
			newQuantity, err := strconv.Atoi(parts[2])
			if err != nil || newQuantity < 0 {
				fmt.Println("Ошибка: количество должно быть целым положительным числом")
				continue
			}

			found := false
			for i, p := range products {
				if strings.EqualFold(p.Name, name) {
					products[i].Quantity = newQuantity
					found = true
					fmt.Printf("Количество товара \"%s\" обновлено до %d.\n", name, newQuantity)
					break
				}
			}
			if !found {
				fmt.Printf("Товар \"%s\" не найден.\n", name)
			}

		case "total":
			if len(products) == 0 {
				fmt.Println("Склад пуст")
				continue
			}

			var total float64
			for _, p := range products {
				total += float64(p.Quantity) * p.Price
			}
			fmt.Printf("Общая стоимость: %.2f\n", total)
		
		case "top":
			if len(products) == 0 {
				fmt.Println("Склад пуст")
				continue
			}

			// создаем копию слайса чтобы не менять оригинальный порядок
			sorted := make([]Product, len(products))
			copy(sorted, products)

			// сортируем по цене (от дорогой к дешевой)
			sort.Slice(sorted, func(i, j int) bool {
				return sorted[i].Price > sorted[j].Price
			})

			limit := 3
			if len(sorted) < limit {
				limit = len(sorted)
			}

			fmt.Printf("%-15s %-8s %-8s\n", "Название", "Кол-во", "Цена")
			fmt.Println(strings.Repeat("-", 35))
			for i :=0; i < limit; i++ {
				p := sorted[i]
				fmt.Printf("%-15s %-8d %-8.2f\n", p.Name, p.Quantity, p.Price)
			}
			
		case "find":
			if len(parts) < 2 {
				fmt.Println("Использование: find \"название\"")
				continue
			}
			
			query := parts[1]
			found := false

			fmt.Printf("%-15s %-8s %-8s\n", "Название", "Кол-во", "Цена")
			fmt.Println(strings.Repeat("-", 35))

			for _, p := range products {
				if strings.EqualFold(p.Name, query) {
					fmt.Printf("%-15s %-8d %-8.2f\n", p.Name, p.Quantity, p.Price)
					found = true
				}
			}

			if !found {
				fmt.Printf("Товары по запросу \"%s\" не найдены.\n", query)
			}

		default:
			fmt.Println("Неизвестная команда:", cmd)
		}
	}
}

