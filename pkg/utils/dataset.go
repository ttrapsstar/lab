package utils

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strings"

	"association-rules/pkg/models"
)


func LoadDataset(filePath string) (models.Dataset, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("не удалось открыть файл: %v", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	
	_, err = reader.Read()
	if err != nil {
		return nil, fmt.Errorf("не удалось прочитать заголовок: %v", err)
	}

	transactionMap := make(map[string][]models.Item)

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("ошибка чтения записи: %v", err)
		}

		if len(record) < 3 {
			continue
		}

		invoiceNo := record[0]
		stockCode := record[1]
		
		if strings.HasPrefix(invoiceNo, "C") {
			continue
		}

		item := models.Item(stockCode)
		
		transactionMap[invoiceNo] = append(transactionMap[invoiceNo], item)
	}

	dataset := make(models.Dataset, 0, len(transactionMap))
	for _, items := range transactionMap {
		uniqueItems := make(map[models.Item]bool)
		for _, item := range items {
			uniqueItems[item] = true
		}

		transaction := make(models.Transaction, 0, len(uniqueItems))
		for item := range uniqueItems {
			transaction = append(transaction, item)
		}

		dataset = append(dataset, transaction)
	}

	return dataset, nil
}


func CalculateSupport(itemset []models.Item, dataset models.Dataset) float64 {
	if len(itemset) == 0 {
		return 0
	}

	count := 0
	for _, transaction := range dataset {
		if ContainsAll(transaction, itemset) {
			count++
		}
	}

	return float64(count) / float64(len(dataset))
}


func ContainsAll(transaction models.Transaction, itemset []models.Item) bool {
	transactionMap := make(map[models.Item]bool)
	for _, item := range transaction {
		transactionMap[item] = true
	}

	for _, item := range itemset {
		if !transactionMap[item] {
			return false
		}
	}

	return true
}


func ContainsAny(transaction models.Transaction, itemset []models.Item) bool {
	transactionMap := make(map[models.Item]bool)
	for _, item := range transaction {
		transactionMap[item] = true
	}

	for _, item := range itemset {
		if transactionMap[item] {
			return true
		}
	}

	return false
} 