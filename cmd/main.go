package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"time"

	"association-rules/pkg/algorithms"
	"association-rules/pkg/benchmark"
	"association-rules/pkg/models"
	"association-rules/pkg/utils"
)


var (
	datasetPath   = flag.String("dataset", "", "Путь к CSV-файлу датасета")
	minSupports   = flag.String("min-supports", "0.1,0.2,0.3", "Список значений минимальной поддержки через запятую")
	minConfidences = flag.String("min-confidences", "0.5,0.7,0.9", "Список значений минимальной достоверности через запятую")
	outputDir     = flag.String("output", "results", "Директория для сохранения результатов")
	topRules      = flag.Int("top-rules", 10, "Количество лучших правил для вывода")
	maxLength     = flag.Int("max-length", 3, "Максимальная длина генерируемых наборов")
)

func main() {
	flag.Parse()

	if *datasetPath == "" {
		fmt.Println("Необходимо указать путь к CSV-файлу датасета через флаг -dataset")
		flag.Usage()
		os.Exit(1)
	}

	fmt.Printf("Загрузка датасета из %s...\n", *datasetPath)
	dataset, err := utils.LoadDataset(*datasetPath)
	if err != nil {
		fmt.Printf("Ошибка загрузки датасета: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Датасет загружен успешно. Количество транзакций: %d\n", len(dataset))

	if err := os.MkdirAll(*outputDir, 0755); err != nil {
		fmt.Printf("Ошибка создания директории для результатов: %v\n", err)
		os.Exit(1)
	}

	startTime := time.Now()

	resultsFile, err := os.Create(filepath.Join(*outputDir, "benchmark_results.txt"))
	if err != nil {
		fmt.Printf("Ошибка создания файла результатов: %v\n", err)
		os.Exit(1)
	}
	defer resultsFile.Close()

	fmt.Fprintf(resultsFile, "Информация о системе:\n")
	fmt.Fprintf(resultsFile, "ОС: %s\n", runtime.GOOS)
	fmt.Fprintf(resultsFile, "Архитектура: %s\n", runtime.GOARCH)
	fmt.Fprintf(resultsFile, "Количество ядер: %d\n", runtime.NumCPU())
	fmt.Fprintf(resultsFile, "Версия Go: %s\n", runtime.Version())
	fmt.Fprintf(resultsFile, "Размер датасета: %d транзакций\n", len(dataset))
	fmt.Fprintf(resultsFile, "----------------------------------------\n\n")

	algs := []algorithms.AssociationRulesAlgorithm{
		&algorithms.Apriori{MaxItemsetLength: *maxLength},
		&algorithms.FPGrowth{MaxItemsetLength: *maxLength},
		&algorithms.Eclat{MaxItemsetLength: *maxLength},
	}

	minSupportList := parseFloatList(*minSupports)
	minConfidenceList := parseFloatList(*minConfidences)

	for _, minSupport := range minSupportList {
		for _, minConfidence := range minConfidenceList {
			fmt.Fprintf(resultsFile, "Минимальная поддержка: %.2f, Минимальная достоверность: %.2f\n", minSupport, minConfidence)
			fmt.Fprintf(resultsFile, "----------------------------------------\n")

			fmt.Printf("Запуск экспериментов с minSupport=%.2f, minConfidence=%.2f\n", minSupport, minConfidence)

			results := make([]*benchmark.MetricsResult, 0, len(algs))
			allRules := make(map[string][]models.Rule)

			for _, alg := range algs {
				fmt.Printf("Запуск %s...\n", alg.Name())
				result, rules := benchmark.BenchmarkAlgorithm(alg, dataset, minSupport, minConfidence)
				results = append(results, result)
				allRules[alg.Name()] = rules

				fmt.Fprintf(resultsFile, "Алгоритм: %s\n", result.AlgorithmName)
				fmt.Fprintf(resultsFile, "Время выполнения: %v\n", result.ExecutionTime)
				fmt.Fprintf(resultsFile, "Использовано памяти: %.2f MB\n", result.MemoryUsageMB)
				fmt.Fprintf(resultsFile, "Сгенерировано правил: %d\n", result.RulesGenerated)
				fmt.Fprintf(resultsFile, "\n")

				if len(rules) > 0 {
					rulesFile, err := os.Create(filepath.Join(*outputDir, 
						fmt.Sprintf("rules_%s_%.2f_%.2f.txt", alg.Name(), minSupport, minConfidence)))
					if err != nil {
						fmt.Printf("Ошибка создания файла правил: %v\n", err)
						continue
					}


					sort.Slice(rules, func(i, j int) bool {
						return rules[i].Confidence > rules[j].Confidence
					})


					count := *topRules
					if count > len(rules) {
						count = len(rules)
					}

					for i := 0; i < count; i++ {
						rule := rules[i]
						fmt.Fprintf(rulesFile, "Правило %d: {", i+1)
						for j, item := range rule.Antecedent {
							if j > 0 {
								fmt.Fprint(rulesFile, ", ")
							}
							fmt.Fprint(rulesFile, item)
						}
						fmt.Fprint(rulesFile, "} => {")
						for j, item := range rule.Consequent {
							if j > 0 {
								fmt.Fprint(rulesFile, ", ")
							}
							fmt.Fprint(rulesFile, item)
						}
						fmt.Fprintf(rulesFile, "} (Support: %.4f, Confidence: %.4f, Lift: %.4f)\n", 
							rule.Support, rule.Confidence, rule.Lift)
					}

					rulesFile.Close()
				}
			}


			fmt.Fprintf(resultsFile, "Сравнение алгоритмов:\n")
			

			fastestIndex := 0
			for i := 1; i < len(results); i++ {
				if results[i].ExecutionTime < results[fastestIndex].ExecutionTime {
					fastestIndex = i
				}
			}
			

			lowestMemoryIndex := 0
			for i := 1; i < len(results); i++ {
				if results[i].MemoryUsageMB < results[lowestMemoryIndex].MemoryUsageMB {
					lowestMemoryIndex = i
				}
			}
			
			fmt.Fprintf(resultsFile, "Самый быстрый алгоритм: %s (%.2f мс)\n", 
				results[fastestIndex].AlgorithmName, 
				float64(results[fastestIndex].ExecutionTime.Nanoseconds())/1e6)
				
			fmt.Fprintf(resultsFile, "Алгоритм с наименьшим потреблением памяти: %s (%.2f MB)\n", 
				results[lowestMemoryIndex].AlgorithmName, 
				results[lowestMemoryIndex].MemoryUsageMB)
				

			fmt.Fprintf(resultsFile, "\nОтношение времени выполнения (по сравнению с Apriori):\n")
			aprioriTime := float64(0)
			for _, result := range results {
				if result.AlgorithmName == "Apriori" {
					aprioriTime = float64(result.ExecutionTime.Nanoseconds())
					break
				}
			}
			
			if aprioriTime > 0 {
				for _, result := range results {
					if result.AlgorithmName != "Apriori" {
						ratio := float64(result.ExecutionTime.Nanoseconds()) / aprioriTime
						fmt.Fprintf(resultsFile, "%s / Apriori = %.2f\n", 
							result.AlgorithmName, ratio)
					}
				}
			}
			
			fmt.Fprintf(resultsFile, "\n----------------------------------------\n\n")
		}
	}


	totalTime := time.Since(startTime)
	fmt.Fprintf(resultsFile, "Общее время выполнения всех экспериментов: %v\n", totalTime)

	fmt.Printf("Эксперименты завершены. Результаты сохранены в директории %s\n", *outputDir)
}


func parseFloatList(s string) []float64 {
	var result []float64
	var current float64
	var fraction float64

	for i := 0; i < len(s); i++ {
		ch := s[i]
		if ch >= '0' && ch <= '9' {
			if fraction > 0 {
				fraction /= 10
				current += fraction * float64(ch-'0')
			} else {
				current = current*10 + float64(ch-'0')
			}
		} else if ch == '.' {
			fraction = 1
		} else if ch == ',' {
			result = append(result, current)
			current = 0
			fraction = 0
		}
	}


	if s != "" {
		result = append(result, current)
	}

	return result
} 