package importer

import (
	"fmt"
	"strings"

	"synanalytics/internal/model"

	"github.com/xuri/excelize/v2"
)

// ImportLeavers читает Excel-файл и возвращает срез уволенных сотрудников
// Ожидаемый формат столбцов: A=ФИО, B=Подразделение, C=Причина увольнения
func ImportLeavers(filePath string) ([]model.Leaver, error) {
	f, err := excelize.OpenFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("не удалось открыть файл %s: %w", filePath, err)
	}
	defer f.Close()

	rows, err := f.GetRows(f.GetSheetName(0))
	if err != nil {
		return nil, fmt.Errorf("не удалось прочитать строки: %w", err)
	}

	if len(rows) < 2 {
		return nil, fmt.Errorf("файл пуст или содержит только заголовок")
	}

	var leavers []model.Leaver
	// Пропускаем заголовок (rows[0])
	for i, row := range rows[1:] {
		if len(row) < 3 {
			fmt.Printf("Предупреждение: строка %d содержит < 3 столбцов, пропущена.\n", i+2)
			continue
		}

		reason := strings.TrimSpace(row[2])
		if reason == "" {
			fmt.Printf("Предупреждение: в строке %d не указана причина, пропущена.\n", i+2)
			continue
		}

		// Нормализуем данные: убираем лишние пробелы и приводим к одному регистру,
		// чтобы "низкая зарплата" и "Низкая Зарплата" считались одной причиной
		leavers = append(leavers, model.Leaver{
			FullName:   strings.TrimSpace(row[0]),
			Department: strings.TrimSpace(row[1]),
			Reason:     strings.ToLower(reason),
		})
	}

	return leavers, nil
}
