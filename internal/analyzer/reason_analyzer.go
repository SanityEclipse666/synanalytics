package analyzer

import (
	"sort"
	"strings"
	"synanalytics/internal/model"
)

// ReasonStat хранит причину и количество её упоминаний
type ReasonStat struct {
	Reason     string
	Count      int
	Percentage float64
}

// AnalysisResult содержит итоги анализа
type AnalysisResult struct {
	TopReasons       []ReasonStat
	TotalAnalyzed    int
	DepartmentFilter string
}

// Analyze выполняет основной анализ причин увольнения
func Analyze(leavers []model.Leaver, departmentFilter string, topN int) AnalysisResult {
	// Фильтруем данные, если указан департамент
	var filteredLeavers []model.Leaver
	if departmentFilter != "" {
		for _, leaver := range leavers {
			if strings.EqualFold(leaver.Department, departmentFilter) { // Сравнение без учёта регистра
				filteredLeavers = append(filteredLeavers, leaver)
			}
		}
	} else {
		filteredLeavers = leavers
	}

	totalAnalyzed := len(filteredLeavers)
	if totalAnalyzed == 0 {
		return AnalysisResult{DepartmentFilter: departmentFilter}
	}

	// Считаем количество каждой причины
	reasonCounts := make(map[string]int)
	for _, leaver := range filteredLeavers {
		reasonCounts[leaver.Reason]++
	}

	// Преобразуем map в срез для сортировки
	var stats []ReasonStat
	for reason, count := range reasonCounts {
		stats = append(stats, ReasonStat{
			Reason:     reason,
			Count:      count,
			Percentage: (float64(count) / float64(totalAnalyzed)) * 100.0,
		})
	}

	// Сортируем срез по убыванию количества
	sort.Slice(stats, func(i, j int) bool {
		return stats[i].Count > stats[j].Count
	})

	// Оставляем только ТОП-N
	if len(stats) > topN {
		stats = stats[:topN]
	}

	return AnalysisResult{
		TopReasons:       stats,
		TotalAnalyzed:    totalAnalyzed,
		DepartmentFilter: departmentFilter,
	}
}
