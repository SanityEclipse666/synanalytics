package reporter

import (
	"fmt"
	"os"
	"synanalytics/internal/analyzer"
	"text/tabwriter"
	"unicode"
)

// PrintReport форматирует и выводит результат в консоль.
func PrintReport(result analyzer.AnalysisResult) {
	fmt.Println("╔═══════════════════════════════════════════╗")
	fmt.Println("║     Анализатор причин увольнений          ║")
	fmt.Println("╚═══════════════════════════════════════════╝")

	if result.DepartmentFilter != "" {
		fmt.Printf("\nАнализ для подразделения: \"%s\"\n", result.DepartmentFilter)
	} else {
		fmt.Println("\nАнализ по всей компании")
	}
	fmt.Printf("Всего проанализировано записей: %d\n\n", result.TotalAnalyzed)

	if result.TotalAnalyzed == 0 {
		fmt.Println("Нет данных для отображения по заданным фильтрам.")
		return
	}

	fmt.Println("--- ТОП ПРИЧИН УВОЛЬНЕНИЯ ---")
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', tabwriter.Debug)
	fmt.Fprintln(w, "Рейтинг\tПричина увольнения\tКол-во\tДоля (%)")
	fmt.Fprintln(w, "-------\t--------------------\t------\t--------")

	for i, stat := range result.TopReasons {
		// Делаем первую букву заглавной для красоты
		runes := []rune(stat.Reason)
		if len(runes) > 0 {
			runes[0] = unicode.ToUpper(runes[0])
		}
		reasonStr := string(runes)

		fmt.Fprintf(w, "%d \t%s\t%d\t%.1f%%\n", i+1, reasonStr, stat.Count, stat.Percentage)
	}

	w.Flush()
}
