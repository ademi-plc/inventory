package main

import (
	"bufio" // для чтения строк с клавиатуры
	"database/sql"
	"fmt" // для вывода в консоль
	"os" // для работы с файловой системой
	"os/signal"
	"strings" // для работы со строками - разбиение, удаление пробелов, сравнение
	"strconv" // для преобразования строк в числа
	"syscall"

	_ "github.com/lib/pq"
)

// создаем новые структуры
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

// --- ВСПОМОГАТЕЛЬНЫЕ ФУНКЦИИ ---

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
	// подключаемся к базе данных
	connStr := "user=ademi dbname=inventory sslmode=disable password=123456"
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		fmt.Println("База недоступна:", err)
		return
	}
	defer db.Close()

	// проверяем что БД отвечает
	err = db.Ping()
	if err != nil {
		fmt.Println("Ошибка ping БД:", err)
		return
	}
	fmt.Println("Подключено к PostgreSQL!")
	
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// перехват сигналов Ctrl+C и SIGTERM
	go func() {
		<-sigChan
		fmt.Println("\nПолучен сигнал завершения. Выход...")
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
			fmt.Println("Выход...")
			return

		case "list":
			// LEFT JOIN нужен чтоб показывать даже товары без цены или кол-ва
			rows, err := db.Query(`
				SELECT p.name,
					COALESCE((SELECT price FROM prices WHERE product_id = p.id ORDER BY date DESC, id DESC LIMIT 1), 0) as price,
					COALESCE((SELECT quantity FROM quantities WHERE product_id = p.id ORDER BY date DESC, id DESC LIMIT 1), 0) as quantity
				FROM products p
				ORDER BY p.id
			`)
			if err != nil {
				fmt.Println("Ошибка запроса:", err)
				continue
			}
			defer rows.Close()

			var hasRows bool
			fmt.Printf("%-20s %-10s %-10s\n", "Название", "Кол-во", "Цена")
			fmt.Println(strings.Repeat("-", 45))

			for rows.Next() {
				var name string
				var price float64
				var quantity int
				err := rows.Scan(&name, &price, &quantity)
				if err != nil {
					fmt.Println("Ошибка сканирования:", err)
					continue
				}
				hasRows = true
				fmt.Printf("%-20s %-10d %-10.2f\n", name, quantity, price)
			}

			if !hasRows {
				fmt.Println("Склад пуст")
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
			var exists bool
			err = db.QueryRow("SELECT EXISTS(SELECT 1 FROM products WHERE name = $1)", name).Scan(&exists)
			if err != nil {
				fmt.Println("Ошибка проверки товара:", err)
				continue
			}
			if exists {
				fmt.Printf("Товар \"%s\" уже существует. Используйте update для изменения.\n", name)
				continue
			}

			// добавляем товар и сраполучаем его новый ID
			var newID int
			err = db.QueryRow("INSERT INTO products (name) VALUES ($1) RETURNING id", name).Scan(&newID)
			if err != nil {
				fmt.Println("Ошибка добавления товара:", err)
			}

			// добавляем цену
			_, err = db.Exec(`INSERT INTO prices (product_id, price, date) VALUES ($1, $2, CURRENT_DATE)`, newID, price)
			if err != nil {
				fmt.Println("Ошибка добавления цены:", err)
				continue
			}

			// добавляем кол-во (если 0 все равно добавляем запись)
			_, err = db.Exec(`INSERT INTO quantities (product_id, quantity, date) VALUES ($1, $2, CURRENT_DATE)`, newID, quantity)
			if err != nil {
				fmt.Println("Ошибка добавления количества:", err)
				continue
			}

			fmt.Printf("Товар \"%s\" добавлен с ID %d.\n", name, newID)
			
		case "delete":
			if len(parts) < 2 {
				fmt.Println("Использование: delete \"название\"")
				continue
			}

			name := parts[1]

			// проверяем есть ли товар с таким именем
			var id int
			err := db.QueryRow("SELECT id FROM products WHERE name = $1", name).Scan(&id)
			if err == sql.ErrNoRows {
				fmt.Printf("Товар \"%s\" не найден.\n", name)
				continue
			}
			if err != nil {
				fmt.Println("Ошибка поиска товара:", err)
				continue
			}

			// удаляем товар
			_, err = db.Exec("DELETE FROM products WHERE id = $1", id)
			if err != nil {
				fmt.Println("Ошибка удаления товара:", err)
				continue
			}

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

			// проверяем есть ли товар
			var id int
			err = db.QueryRow("SELECT id FROM products WHERE name = $1", name).Scan(&id)
			if err == sql.ErrNoRows {
				fmt.Printf("Товар \"%s\" не найден.\n", name)
				continue
			}
			if err != nil {
				fmt.Println("Ошибка поиска товара:", err)
			}

			// добавляем новую запись о кол-ве с датой
			_, err = db.Exec(`
    			INSERT INTO quantities (product_id, quantity, date) 
    			VALUES ($1, $2, CURRENT_DATE)
			`, id, newQuantity)
			if err != nil {
				fmt.Println("Ошибка обновления количества:", err)
				continue
			}

			fmt.Printf("Количество товара \"%s\" обновлено до %d.\n", name, newQuantity)

		case "total":
			var total float64
			err := db.QueryRow(`
				SELECT COALESCE(SUM(
					(SELECT quantity FROM quantities WHERE product_id = p.id ORDER BY date DESC, id DESC LIMIT 1) *
					(SELECT price FROM prices WHERE product_id = p.id ORDER BY date DESC, id DESC LIMIT 1)
				), 0)
				FROM products p
			`).Scan(&total)
			if err != nil {
				fmt.Println("Ошибка подсчета стоимости:", err)
				continue
			}

			if total == 0 {
				fmt.Println("Склад пуст")
				continue
			}

			fmt.Printf("Общая стоимость: %.2f\n", total)
		
		case "top":
			rows, err := db.Query(`
				SELECT p.name,
					COALESCE((SELECT price FROM prices WHERE product_id = p.id ORDER BY date DESC, id DESC LIMIT 1), 0) as price,
					COALESCE((SELECT quantity FROM quantities WHERE product_id = p.id ORDER BY date DESC, id DESC LIMIT 1), 0) as quantity
				FROM products p
				ORDER BY price DESC
				LIMIT 3
			`)
			if err != nil {
				fmt.Println("Ошибка запроса:", err)
				continue
			}
			defer rows.Close()

			var hasRows bool
			fmt.Printf("%-20s %-10s %-10s\n", "Название", "Кол-во", "Цена")
			fmt.Println(strings.Repeat("-", 45))

			for rows.Next() {
				var name string
				var price float64
				var quantity int
				err := rows.Scan(&name, &price, &quantity)
				if err != nil {
					fmt.Println("Ошибка сканирования:", err)
					continue
				}
				hasRows = true
				fmt.Printf("%-20s %-10d %-10.2f\n", name, quantity, price)
			}

			if !hasRows {
				fmt.Println("Склад пуст")
			}
			
		case "find":
			if len(parts) < 2 {
				fmt.Println("Использование: find \"название\"")
				continue
			}
			
			query := parts[1]
			rows, err := db.Query(`
				SELECT p.name,
					COALESCE((SELECT price FROM prices WHERE product_id = p.id ORDER BY date DESC, id DESC LIMIT 1), 0) as price,
					COALESCE((SELECT quantity FROM quantities WHERE product_id = p.id ORDER BY date DESC, id DESC LIMIT 1), 0) as quantity
				FROM products p
				WHERE p.name ILIKE $1
			`, "%"+query+"%")
			if err != nil {
				fmt.Println("Ошибка запроса:", err)
				continue
			}
			defer rows.Close()

			var hasRows bool
			fmt.Printf("%-20s %-10s %-10s\n", "Название", "Кол-во", "Цена")
			fmt.Println(strings.Repeat("-", 45))

			for rows.Next() {
				var name string
				var price float64
				var quantity int
				err := rows.Scan(&name, &price, &quantity)
				if err != nil {
					fmt.Println("Ошибка сканирования:", err)
					continue
				}
				hasRows = true
				fmt.Printf("%-20s %-10d %-10.2f\n", name, quantity, price)
			}

			if !hasRows {
				fmt.Printf("Товары по запросу \"%s\" не найдены.\n", query)
			}

		default:
			fmt.Println("Неизвестная команда:", cmd)
		}
	}
}
