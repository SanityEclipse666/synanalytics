package main

import (
	"flag"
	"fmt"
	"log"

	"synanalytics/internal/analyzer"
	"synanalytics/internal/importer"
	"synanalytics/internal/reporter"
)

func main() {
	// 1. Определяем флаги
	filePath := flag.String("file", "data/leavers.xlsx", "Путь к Excel-файлу с данными.")
	department := flag.String("dept", "", "Название подразделения для фильтрации (необязательно).")
	topN := flag.Int("top", 5, "Количество ТОП-причин для вывода.")
	flag.Parse()

	// 2. Загружаем данные
	fmt.Printf("... Загрузка данных из файла: %s\n", *filePath)
	leavers, err := importer.ImportLeavers(*filePath)
	if err != nil {
		log.Fatalf("Ошибка при импорте данных: %v", err)
	}
	fmt.Printf("Успешно загружено %d записей.\n", len(leavers))

	// 3. Анализируем
	result := analyzer.Analyze(leavers, *department, *topN)

	// 4. Выводим отчёт
	reporter.PrintReport(result)
}
