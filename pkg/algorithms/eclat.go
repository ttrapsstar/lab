package algorithms

import (
	"association-rules/pkg/models"
	"sort"
	"strings"
)

type Eclat struct{
	MaxItemsetLength int
}

func (e *Eclat) Name() string {
	return "Eclat"
}

type Tidset map[int]bool


type EclatItem struct {
	Item   models.Item
	Tidset Tidset
}

func (e *Eclat) FindFrequentItemsets(dataset models.Dataset, minSupport float64) []models.ItemSet {
	maxLength := 3
	if e.MaxItemsetLength > 0 {
		maxLength = e.MaxItemsetLength
	}
	
	verticalDB := make(map[models.Item]Tidset)
	for tid, transaction := range dataset {
		uniqueItems := make(map[models.Item]bool)
		for _, item := range transaction {
			uniqueItems[item] = true
		}
		
		for item := range uniqueItems {
			if verticalDB[item] == nil {
				verticalDB[item] = make(Tidset)
			}
			verticalDB[item][tid] = true
		}
	}
	
	minCount := int(minSupport * float64(len(dataset)))
	frequentItems := []EclatItem{}
	
	for item, tidset := range verticalDB {
		if len(tidset) >= minCount {
			frequentItems = append(frequentItems, EclatItem{
				Item:   item,
				Tidset: tidset,
			})
		}
	}
	

	sort.Slice(frequentItems, func(i, j int) bool {
		if len(frequentItems[i].Tidset) != len(frequentItems[j].Tidset) {
			return len(frequentItems[i].Tidset) > len(frequentItems[j].Tidset)
		}
		return string(frequentItems[i].Item) < string(frequentItems[j].Item)
	})
	
	resultMap := make(map[string]models.ItemSet)
	
	for _, eclatItem := range frequentItems {
		support := float64(len(eclatItem.Tidset)) / float64(len(dataset))
		
		key := string(eclatItem.Item)
		
		resultMap[key] = models.ItemSet{
			Items:   []models.Item{eclatItem.Item},
			Support: support,
		}
	}
	
	e.eclatOptimized(frequentItems, nil, dataset, minCount, resultMap, maxLength)
	
	result := make([]models.ItemSet, 0, len(resultMap))
	for _, itemset := range resultMap {
		result = append(result, itemset)
	}
	
	return result
}

func (e *Eclat) eclatOptimized(
	items []EclatItem,
	prefix []models.Item,
	dataset models.Dataset,
	minCount int,
	resultMap map[string]models.ItemSet,
	maxLength int,
) {
	if len(prefix) >= maxLength {
		return
	}
	

	intersectionCache := make(map[string]Tidset)
	

	for i, item := range items {
		newPrefix := make([]models.Item, len(prefix)+1)
		copy(newPrefix, prefix)
		newPrefix[len(prefix)] = item.Item
		
		if len(newPrefix) > maxLength {
			continue
		}
		
		sort.Slice(newPrefix, func(i, j int) bool {
			return string(newPrefix[i]) < string(newPrefix[j])
		})
		

		key := e.itemsetToKey(newPrefix)
		
		support := float64(len(item.Tidset)) / float64(len(dataset))
		
		resultMap[key] = models.ItemSet{
			Items:   newPrefix,
			Support: support,
		}
		
		if i+1 < len(items) && len(newPrefix) < maxLength {
			newItems := []EclatItem{}
			
			for j := i + 1; j < len(items); j++ {
				cacheKey := string(item.Item) + "-" + string(items[j].Item)
				
				var intersection Tidset
				if cachedIntersection, exists := intersectionCache[cacheKey]; exists {
					intersection = cachedIntersection
				} else {
					intersection = e.optimizedIntersect(item.Tidset, items[j].Tidset)
					intersectionCache[cacheKey] = intersection
				}
				
				if len(intersection) >= minCount {
					newItems = append(newItems, EclatItem{
						Item:   items[j].Item,
						Tidset: intersection,
					})
				}
			}
			
			if len(newItems) > 0 {
				sort.Slice(newItems, func(i, j int) bool {
					if len(newItems[i].Tidset) != len(newItems[j].Tidset) {
						return len(newItems[i].Tidset) > len(newItems[j].Tidset)
					}
					return string(newItems[i].Item) < string(newItems[j].Item)
				})
				
				e.eclatOptimized(newItems, newPrefix, dataset, minCount, resultMap, maxLength)
			}
		}
	}
}

func (e *Eclat) itemsetToKey(items []models.Item) string {
	if len(items) == 0 {
		return ""
	}
	
	if len(items) == 1 {
		return string(items[0])
	}
	
	var sb strings.Builder
	for _, item := range items {
		sb.WriteString(string(item))
		sb.WriteString(",")
	}
	return sb.String()
}


func (e *Eclat) optimizedIntersect(tidset1, tidset2 Tidset) Tidset {
	result := make(Tidset)


	var smaller, larger Tidset
	if len(tidset1) < len(tidset2) {
		smaller, larger = tidset1, tidset2
	} else {
		smaller, larger = tidset2, tidset1
	}
	
	for tid := range smaller {
		if larger[tid] {
			result[tid] = true
		}
	}
	
	return result
}


func (e *Eclat) GenerateRules(dataset models.Dataset, frequentItemsets []models.ItemSet, minConfidence float64) []models.Rule {
	apriori := &Apriori{}
	return apriori.GenerateRules(dataset, frequentItemsets, minConfidence)
} 