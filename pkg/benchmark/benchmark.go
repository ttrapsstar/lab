package benchmark

import (
	"fmt"
	"runtime"
	"time"

	"association-rules/pkg/algorithms"
	"association-rules/pkg/models"
)

type MetricsResult struct {
	AlgorithmName  string
	MinSupport     float64
	MinConfidence  float64
	ExecutionTime  time.Duration
	MemoryUsageMB  float64
	RulesGenerated int
}

func BenchmarkAlgorithm(
	alg algorithms.AssociationRulesAlgorithm,
	dataset models.Dataset,
	minSupport float64,
	minConfidence float64,
) (*MetricsResult, []models.Rule) {
	start := time.Now()
	
	runtime.GC()
	

	var memStatsBefore runtime.MemStats
	runtime.ReadMemStats(&memStatsBefore)
	
	frequentItemsets := alg.FindFrequentItemsets(dataset, minSupport)
	
	rules := alg.GenerateRules(dataset, frequentItemsets, minConfidence)
	
	var memStatsAfter runtime.MemStats
	runtime.ReadMemStats(&memStatsAfter)
	
	executionTime := time.Since(start)
	
	memoryUsageMB := float64(memStatsAfter.TotalAlloc-memStatsBefore.TotalAlloc) / 1024 / 1024
	
	result := &MetricsResult{
		AlgorithmName:  alg.Name(),
		MinSupport:     minSupport,
		MinConfidence:  minConfidence,
		ExecutionTime:  executionTime,
		MemoryUsageMB:  memoryUsageMB,
		RulesGenerated: len(rules),
	}
	
	return result, rules
}

func PrintResult(result *MetricsResult) {
	fmt.Printf("Алгоритм: %s\n", result.AlgorithmName)
	fmt.Printf("Минимальная поддержка: %.2f\n", result.MinSupport)
	fmt.Printf("Минимальная достоверность: %.2f\n", result.MinConfidence)
	fmt.Printf("Время выполнения: %v\n", result.ExecutionTime)
	fmt.Printf("Использовано памяти: %.2f MB\n", result.MemoryUsageMB)
	fmt.Printf("Сгенерировано правил: %d\n", result.RulesGenerated)
	fmt.Println("-----------------------------------")
}

func PrintRules(rules []models.Rule, limit int) {
	fmt.Printf("Топ %d правил (по достоверности):\n", limit)
	
	count := limit
	if count > len(rules) {
		count = len(rules)
	}
	
	for i := 0; i < count; i++ {
		rule := rules[i]
		fmt.Printf("Правило %d: {", i+1)
		for j, item := range rule.Antecedent {
			if j > 0 {
				fmt.Print(", ")
			}
			fmt.Print(item)
		}
		fmt.Print("} => {")
		for j, item := range rule.Consequent {
			if j > 0 {
				fmt.Print(", ")
			}
			fmt.Print(item)
		}
		fmt.Printf("} (Support: %.4f, Confidence: %.4f, Lift: %.4f)\n", 
			rule.Support, rule.Confidence, rule.Lift)
	}
	fmt.Println("-----------------------------------")
} 