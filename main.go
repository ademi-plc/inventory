package main

import (
	"bufio" // для чтения строк с клавиатуры
	"encoding/json" // для работы с JSON (чтение и запись файла)
	"fmt" // для вывода в консоль
	"os" // для работы с файловой системой
	"os/signal"
	"strings" // для работы со строками - разбиение, удаление пробелов, сравнение
	"sort" // для сортировки, понадобится в команде top
	"strconv" // для преобразования строк в числа
	"syscall"
	"time"
)

// создаем новые структуры для обновленного JSON
type Product struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type Price struct {
	ProductID int     `json:"product_id"`
	Price     float64 `json:"price"`
	Date      string  `json:"date"`
}

type Quantity struct {
	ProductID int    `json:"product_id"`
	Quantity  int    `json:"quantity"`
	Date      string `json:"date"`
}

// --- ГЛОБАЛЬНЫЕ ПЕРЕМЕННЫЕ ---
var products []Product // глобальное хранилище товаров
var prices []Price
var quantities []Quantity

// сгружаем данные из storage.json
func loadData() {
	file, err := os.ReadFile("storage.json")
	if err != nil {
		return // если файла нет начинаем с пустого списка
	}

	// врменная структура зеркало корня json
	var data struct {
		Products   []Product  `json:"products"`
		Prices     []Price    `json:"prices"`
		Quantities []Quantity `json:"quantities"`
	}

	err = json.Unmarshal(file, &data)
	if err != nil {
		fmt.Println("Ошибка чтения JSON:", err)
		return
	}

	products = data.Products
	prices = data.Prices
	quantities = data.Quantities
}

// сохранение данных в storage.json
func saveData() {
	data := struct {
		Products   []Product  `json:"products"`
		Prices     []Price    `json:"prices"`
		Quantities []Quantity `json:"quantities"`
	}{
		Products:   products,
		Prices:     prices,
		Quantities: quantities,
	}
	
	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		fmt.Println("Ошибка сохранения JSON:", err)
		return
	}

	err = os.WriteFile("storage.json", jsonData, 0644)
	if err != nil {
		fmt.Println("Ошибка записи файла:", err)
	}
}

// --- ВСПОМОГАТЕЛЬНЫЕ ФУНКЦИИ ---

// getNextProductID возвращает след доступный ID для товара
func getNextProductID() int {
	maxID := 0
	for _, p := range products {
		if p.ID > maxID {
			maxID = p.ID
		}
	}
	return maxID + 1
}

// findProductIndexByName ищет товар по имени (регистронезависимый) и возвращает и индекс и указатель на него
func findProductIndexByName(name string) (int, *Product) {
	for i, p := range products {
		if strings.EqualFold(p.Name, name) {
			return i, &p
		}
	}
	return -1, nil
}

// находим актуальную цену товара
func getLatestPrice(productID int) float64 {
	var latest Price
	for _, p := range prices {
		if p.ProductID == productID && p.Date > latest.Date {
			latest = p
		}
	}
	return latest.Price
}

// добавляет новую запись цены на сегодняшную дату
func setPrice(productID int, price float64) {
	today := time.Now().Format("2006-01-02")
	prices = append(prices, Price{
		ProductID: productID,
		Price:     price,
		Date:      today,
	})
}

// добавляет новую запись кол-ва на сегодняшную дату
func setQuantity(productID int, quantity int) {
	today := time.Now().Format("2006-01-02")
	quantities = append(quantities, Quantity{
		ProductID: productID,
		Quantity:  quantity,
		Date:      today,
	})
}

// удаляет все записи о цене товара
func removePricesByProductID(productID int) {
	var newPrices []Price
	for _, p := range prices {
		if p.ProductID != productID {
			newPrices = append(newPrices, p)
		}
	}
	prices = newPrices
}

// удаляем все записи о кол-ве товара
func removeQuantitiesByProductID(productID int) {
	var newQuantities []Quantity
	for _, q := range quantities {
		if q.ProductID != productID {
			newQuantities = append(newQuantities, q)
		}
	}
	quantities = newQuantities
}

// находим актуальное кол-во товара
func getLatestQuantity(productID int) int {
	var latest Quantity
	for _, q := range quantities {
		if q.ProductID == productID && q.Date > latest.Date {
			latest = q
		}
	}
	return latest.Quantity
}

// parseCommand разбивает строку на команду и аргументы, учитывая кавычки
func parseCommand(input string) []string {
	var result []string
	var current strings.Builder
	insideQuotes := false

	for _, ch := range input {
		switch {
		case ch == '"':
			insideQuotes = !insideQuotes
		case ch == ' ' && !insideQuotes:
			if current.Len() > 0 {
				result = append(result, current.String())
				current.Reset()
			}
		default:
			current.WriteRune(ch)
		}

	}
	if current.Len() > 0 {
		result = append(result, current.String())
	}
	return result
}

// --- ОСНОВНАЯ Ф-ИЯ main ---

func main() {
	loadData()
	
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// перехват сигналов Ctrl+C и SIGTERM
	go func() {
		<-sigChan
		fmt.Println("\nПолучен сигнал завершения. Сохраняю данные...")
		saveData()
		os.Exit(0)
	}()

	fmt.Println("Консольный инвентаризатор склада (с историей цен)")
	fmt.Println("Введите команду (add, list, delete, update, total, top, exit)")
	
	scanner := bufio.NewScanner(os.Stdin)

	for scanner.Scan() {
		input := strings.TrimSpace(scanner.Text())
		if input == "" {
			continue
		}
		
		parts := parseCommand(input)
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
			fmt.Printf("%-20s %-10s %-10s\n", "Название", "Кол-во", "Цена")
			fmt.Println(strings.Repeat("-", 45))
			for _, p := range products {
				price := getLatestPriсe(p.ID)
				qty := getLatestQuantity(p.ID)
				fmt.Printf("%-20s %-10d %-10.2f\n", p.Name, qty, price)
			}
		
		case "add":
			if len(parts) < 3 {
				fmt.Println("Использование: add \"название\" цена [количество]")
				fmt.Println("  количество - опционально, по умолчанию 0")
				continue
			}

			name := parts[1]

			price, err := strconv.ParseFloat(parts[2], 64)
			if err != nil || price < 0 {
				fmt.Println("Ошибка: цена должна быть положительным числом")
				continue
			}

			quantity := 0
			if len(parts) >= 4 {
				qty, err := strconv.Atoi(parts[3])
				if err != nil || qty < 0 {
					fmt.Println("Ошибка: кол-во должно быть целым числом")
					continue
				}
				quantity = qty
			}
			
			// проверка есть ли продукт с таким названием
			idx, _ := findProductIndexByName(name)
			if idx != -1 {
				fmt.Printf("Товар \"%s\" уже существует. Используйте update для изменения.\n", name)
				continue
			}
			
			newID := getNextProductID()
			products = append(products, Product{
				ID:    newID,
				Name:  name,
			})
			setPrice(newID, price)
			setQuantity(newID, quantity)
			fmt.Printf("Товар \"%s\" добавлен с ID %d.\n", name, newID)
			
		case "delete":
			if len(parts) < 2 {
				fmt.Println("Использование: delete \"название\"")
				continue
			}

			name := parts[1]
			idx, p := findProductIndexByName(name)
			if idx == -1 {
				fmt.Printf("Товар \"%s\" не найден.\n", name)
				continue
			}
			// удаляем из products
			products = append(products[:idx], products[idx+1:]...)
			// удаляем запись о кол-ве
			removePricesByProductID(p.ID)
			removeQuantitiesByProductID(p.ID)
			fmt.Printf("Товар \"%s\" удален.\n", name)
		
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

			idx, p := findProductIndexByName(name)
			if idx == -1 {
				fmt.Printf("Товар \"%s\" не найден.\n", name)
				continue
			}
			
			setQuantity(p.ID, newQuantity)
			fmt.Printf("Кол-во товара \"%s\" обновлено до %d.\n", name, newQuantity)

		case "total":
			if len(products) == 0 {
				fmt.Println("Склад пуст")
				continue
			}

			var total float64
			for _, p := range products {
				price := getLatestPriсe(p.ID)
				qty := getLatestQuantity(p.ID)
				total += float64(qty) * price
			}
			fmt.Printf("Общая стоимость: %.2f\n", total)
		
		case "top":
			if len(products) == 0 {
				fmt.Println("Склад пуст")
				continue
			}

			type item struct {
				Name  string
				Price float64
				Qty   int
			}

			var items []item
			for _, p := range products {
				items = append(items, item {
					Name:  p.Name,
					Price: getLatestPriсe(p.ID),
					Qty:   getLatestQuantity(p.ID),
				})
			}
		
			// сортируем по цене (от дорогой к дешевой)
			sort.Slice(items, func(i, j int) bool {
				return items[i].Price > items[j].Price
			})

			limit := 3
			if len(items) < limit {
				limit = len(items)
			}

			fmt.Printf("%-20s %-10s %-10s\n", "Название", "Кол-во", "Цена")
			fmt.Println(strings.Repeat("-", 45))
			for i :=0; i < limit; i++ {
				it := items[i]
				fmt.Printf("%-20s %-10d %-10.2f\n", it.Name, it.Qty, it.Price)
			}
			
		case "find":
			if len(parts) < 2 {
				fmt.Println("Использование: find \"название\"")
				continue
			}
			
			query := parts[1]
			found := false

			fmt.Printf("%-20s %-10s %-10s\n", "Название", "Кол-во", "Цена")
			fmt.Println(strings.Repeat("-", 45))

			for _, p := range products {
				if strings.EqualFold(p.Name, query) {
					price := getLatestPriсe(p.ID)
					qty := getLatestQuantity(p.ID)
					fmt.Printf("%-20s %-10d %-10.2f\n", p.Name, qty, price)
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
