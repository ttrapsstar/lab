package algorithms

import (
	"association-rules/pkg/models"
	"association-rules/pkg/utils"
	"sort"
)

type Apriori struct{
	MaxItemsetLength int
}

func (a *Apriori) Name() string {
	return "Apriori"
}

func (a *Apriori) FindFrequentItemsets(dataset models.Dataset, minSupport float64) []models.ItemSet {
	maxLength := 3
	if a.MaxItemsetLength > 0 {
		maxLength = a.MaxItemsetLength
	}

	transactionMap := make([]map[models.Item]bool, len(dataset))
	for i, transaction := range dataset {
		transactionMap[i] = make(map[models.Item]bool)
		for _, item := range transaction {
			transactionMap[i][item] = true
		}
	}

	singleItems := a.findFrequentSingleItems(dataset, minSupport)
	
	if len(singleItems) == 0 {
		return []models.ItemSet{}
	}
	
	var allFrequentItemsets []models.ItemSet
	
	for _, itemset := range singleItems {
		allFrequentItemsets = append(allFrequentItemsets, itemset)
	}
	
	k := 2
	prevFrequentItemsets := singleItems
	
	frequentItemsetsMap := make(map[string]bool)
	for _, itemset := range singleItems {
		key := itemsetToString(itemset.Items)
		frequentItemsetsMap[key] = true
	}
	
	for len(prevFrequentItemsets) > 0 && k <= maxLength {
		candidates := a.generateCandidatesOptimized(prevFrequentItemsets, k, frequentItemsetsMap)
		
		frequentItemsets := []models.ItemSet{}
		
		candidateSupports := a.calculateSupportForCandidates(candidates, transactionMap, len(dataset))
		
		for _, candidate := range candidates {
			candidateKey := itemsetToString(candidate.Items)
			support := candidateSupports[candidateKey]
			
			if support >= minSupport {
				candidate.Support = support
				frequentItemsets = append(frequentItemsets, candidate)
				allFrequentItemsets = append(allFrequentItemsets, candidate)
				frequentItemsetsMap[candidateKey] = true
			}
		}
		
		if len(frequentItemsets) == 0 {
			break
		}
		
		prevFrequentItemsets = frequentItemsets
		k++
	}
	
	return allFrequentItemsets
}

func (a *Apriori) findFrequentSingleItems(dataset models.Dataset, minSupport float64) []models.ItemSet {
	itemCounts := make(map[models.Item]int)
	for _, transaction := range dataset {
		uniqueItems := make(map[models.Item]bool)
		for _, item := range transaction {
			uniqueItems[item] = true
		}
		
		for item := range uniqueItems {
			itemCounts[item]++
		}
	}
	
	frequentItems := []models.ItemSet{}
	for item, count := range itemCounts {
		support := float64(count) / float64(len(dataset))
		if support >= minSupport {
			frequentItems = append(frequentItems, models.ItemSet{
				Items:   []models.Item{item},
				Support: support,
			})
		}
	}
	
	sort.Slice(frequentItems, func(i, j int) bool {
		return string(frequentItems[i].Items[0]) < string(frequentItems[j].Items[0])
	})
	
	return frequentItems
}

func itemsetToString(items []models.Item) string {
	result := ""
	for _, item := range items {
		result += string(item) + ","
	}
	return result
}

func (a *Apriori) generateCandidatesOptimized(prevFrequentItemsets []models.ItemSet, k int, frequentItemsetsMap map[string]bool) []models.ItemSet {
	candidates := []models.ItemSet{}
	
	if k == 2 {
		for i := 0; i < len(prevFrequentItemsets); i++ {
			for j := i + 1; j < len(prevFrequentItemsets); j++ {
				newItems := make([]models.Item, 2)
				newItems[0] = prevFrequentItemsets[i].Items[0]
				newItems[1] = prevFrequentItemsets[j].Items[0]
				
				sort.Slice(newItems, func(i, j int) bool {
					return string(newItems[i]) < string(newItems[j])
				})
				
				candidates = append(candidates, models.ItemSet{
					Items: newItems,
				})
			}
		}
		return candidates
	}
	
	for i := 0; i < len(prevFrequentItemsets); i++ {
		for j := i + 1; j < len(prevFrequentItemsets); j++ {
			if !sameFirstItems(prevFrequentItemsets[i].Items, prevFrequentItemsets[j].Items, k-2) {
				continue
			}
			
			newItems := make([]models.Item, k)
			copy(newItems, prevFrequentItemsets[i].Items)
			newItems[k-1] = prevFrequentItemsets[j].Items[k-2]
			
			sort.Slice(newItems, func(i, j int) bool {
				return string(newItems[i]) < string(newItems[j])
			})
			
			if a.allSubsetsFrequentOptimized(newItems, k, frequentItemsetsMap) {
				candidates = append(candidates, models.ItemSet{
					Items: newItems,
				})
			}
		}
	}
	
	return candidates
}


func sameFirstItems(items1, items2 []models.Item, n int) bool {
	if len(items1) < n || len(items2) < n {
		return false
	}
	
	for i := 0; i < n; i++ {
		if items1[i] != items2[i] {
			return false
		}
	}
	
	return true
}


func (a *Apriori) allSubsetsFrequentOptimized(itemset []models.Item, k int, frequentItemsetsMap map[string]bool) bool {

	for i := 0; i < len(itemset); i++ {

		subset := make([]models.Item, len(itemset)-1)
		copy(subset, itemset[:i])
		copy(subset[i:], itemset[i+1:])
		
		subsetKey := itemsetToString(subset)
		if !frequentItemsetsMap[subsetKey] {
			return false
		}
	}
	
	return true
}


func (a *Apriori) calculateSupportForCandidates(candidates []models.ItemSet, transactionMap []map[models.Item]bool, datasetSize int) map[string]float64 {
	supportCounts := make(map[string]int)
	
	for _, transaction := range transactionMap {
		for _, candidate := range candidates {
			containsAll := true
			for _, item := range candidate.Items {
				if !transaction[item] {
					containsAll = false
					break
				}
			}
			
			if containsAll {
				key := itemsetToString(candidate.Items)
				supportCounts[key]++
			}
		}
	}
	
	supportValues := make(map[string]float64)
	for key, count := range supportCounts {
		supportValues[key] = float64(count) / float64(datasetSize)
	}
	
	return supportValues
}

func (a *Apriori) GenerateRules(dataset models.Dataset, frequentItemsets []models.ItemSet, minConfidence float64) []models.Rule {
	rules := []models.Rule{}
	
	for _, itemset := range frequentItemsets {
		if len(itemset.Items) > 1 {
			a.generateRulesFromItemsetOptimized(itemset, dataset, minConfidence, &rules)
		}
	}
	
	sort.Slice(rules, func(i, j int) bool {
		return rules[i].Confidence > rules[j].Confidence
	})
	
	return rules
}

func (a *Apriori) generateRulesFromItemsetOptimized(
	itemset models.ItemSet,
	dataset models.Dataset,
	minConfidence float64,
	rules *[]models.Rule,
) {
	for i := 1; i < len(itemset.Items); i++ {
		subsets := a.generateSubsetsOptimized(itemset.Items, i)
		
		for _, antecedent := range subsets {
			consequent := a.difference(itemset.Items, antecedent)
			
			antecedentSupport := utils.CalculateSupport(antecedent, dataset)
			confidence := itemset.Support / antecedentSupport
			
			if confidence >= minConfidence {
				consequentSupport := utils.CalculateSupport(consequent, dataset)
				lift := confidence / consequentSupport
				
				*rules = append(*rules, models.Rule{
					Antecedent: antecedent,
					Consequent: consequent,
					Support:    itemset.Support,
					Confidence: confidence,
					Lift:       lift,
				})
			}
		}
	}
}

func (a *Apriori) generateSubsetsOptimized(items []models.Item, size int) [][]models.Item {
	if size <= 0 || size > len(items) {
		return [][]models.Item{}
	}
	
	result := [][]models.Item{}
	
	n := len(items)
	
	maxCombinations := 1000
	
	var mask int
	for mask = 0; mask < (1 << n); mask++ {
		bits := 0
		for i := 0; i < n; i++ {
			if (mask & (1 << i)) != 0 {
				bits++
			}
		}
		
		if bits == size {
			subset := make([]models.Item, 0, size)
			for i := 0; i < n; i++ {
				if (mask & (1 << i)) != 0 {
					subset = append(subset, items[i])
				}
			}
			result = append(result, subset)
			
			if len(result) >= maxCombinations {
				break
			}
		}
	}
	
	return result
}

func (a *Apriori) difference(A, B []models.Item) []models.Item {
	bSet := make(map[models.Item]bool)
	for _, item := range B {
		bSet[item] = true
	}
	
	result := make([]models.Item, 0)
	for _, item := range A {
		if !bSet[item] {
			result = append(result, item)
		}
	}
	
	return result
} 