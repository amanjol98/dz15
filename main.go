package main

import "fmt"

func main() {
	const BaseTariff float64 = 0.45    // Цена за 1 кВт·ч
	const HighLoadTax float64 = 0.15   // Налог на высокое потребление - 15%
	const NightDiscount float64 = 0.30 // Ночная скидка - 30%

	var name string
	var power float64
	var time float64
	var isNightMode bool
	var energyUsage float64
	var cost float64
	var category string

	for {
		fmt.Println()
		fmt.Print("Введите название прибора (или 'done'): ")
		fmt.Scan(&name)
		if name == "done" {
			fmt.Println("Расчет завершен.")
			break
		}

		fmt.Print("Мощность (Вт): ")
		fmt.Scan(&power)

		fmt.Print("Время работы (ч): ")
		fmt.Scan(&time)

		fmt.Print("Ночной режим (true/false): ")
		fmt.Scan(&isNightMode)

		energyUsage = power * time / 1000

		if isNightMode {
			energyUsage -= energyUsage * NightDiscount
		}

		if energyUsage > 10 {
			energyUsage += energyUsage * HighLoadTax
		}

		cost = energyUsage * BaseTariff

		switch {
		case power < 100:
			category = "Экономный"
		case 100 <= power && 1000 >= power:
			category = "Стандартный"
		case power > 1000:
			category = "Мощный"
		default:
			fmt.Println("Неверные данные!")
		}

		fmt.Println()

		fmt.Println("---Отчет по прибору---")
		fmt.Printf("Прибор: %s [Категория: %s]\n", name, category)
		fmt.Printf("Расход: %.2f кВт*ч\n", energyUsage)
		fmt.Printf("Итоговая стоимость: %.2f(с учетом налогов)\n", cost)
		fmt.Println("------------------------")

	}
}
