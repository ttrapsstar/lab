package algorithms

import (
	"association-rules/pkg/models"
	"sort"
	"strings"
)


type FPGrowth struct{
	MaxItemsetLength int
}

func (fp *FPGrowth) Name() string {
	return "FP-Growth"
}

type FPNode struct {
	Item     models.Item
	Count    int
	Parent   *FPNode
	Children map[models.Item]*FPNode
	NodeLink *FPNode
}

func NewFPNode(item models.Item, parent *FPNode) *FPNode {
	return &FPNode{
		Item:     item,
		Count:    0,
		Parent:   parent,
		Children: make(map[models.Item]*FPNode),
		NodeLink: nil,
	}
}

type FPTree struct {
	Root      *FPNode
	HeaderMap map[models.Item]*FPNode
}

func NewFPTree() *FPTree {
	return &FPTree{
		Root:      NewFPNode("", nil),
		HeaderMap: make(map[models.Item]*FPNode),
	}
}

func (fp *FPGrowth) FindFrequentItemsets(dataset models.Dataset, minSupport float64) []models.ItemSet {
	maxLength := 3
	if fp.MaxItemsetLength > 0 {
		maxLength = fp.MaxItemsetLength
	}
	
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
	
	frequentItems := make(map[models.Item]int)
	minCount := int(minSupport * float64(len(dataset)))
	for item, count := range itemCounts {
		if count >= minCount {
			frequentItems[item] = count
		}
	}
	
	if len(frequentItems) == 0 {
		return []models.ItemSet{}
	}
	
	orderedItems := make([]models.Item, 0, len(frequentItems))
	for item := range frequentItems {
		orderedItems = append(orderedItems, item)
	}
	
	sort.Slice(orderedItems, func(i, j int) bool {
		if frequentItems[orderedItems[i]] == frequentItems[orderedItems[j]] {
			return string(orderedItems[i]) < string(orderedItems[j])
		}
		return frequentItems[orderedItems[i]] > frequentItems[orderedItems[j]]
	})
	
	itemOrder := make(map[models.Item]int)
	for i, item := range orderedItems {
		itemOrder[item] = i
	}
	
	tree := fp.buildOptimizedFPTree(dataset, frequentItems, itemOrder)
	
	if len(tree.HeaderMap) == 0 {
		return []models.ItemSet{}
	}
	
	resultMap := make(map[string]models.ItemSet)
	
	for item, count := range frequentItems {
		support := float64(count) / float64(len(dataset))
		key := string(item)
		resultMap[key] = models.ItemSet{
			Items:   []models.Item{item},
			Support: support,
		}
	}
	
	fp.mineOptimizedFPTree(tree, nil, minCount, dataset, resultMap, maxLength)
	
	result := make([]models.ItemSet, 0, len(resultMap))
	for _, itemset := range resultMap {
		result = append(result, itemset)
	}
	
	return result
}

func (fp *FPGrowth) buildOptimizedFPTree(dataset models.Dataset, frequentItems map[models.Item]int, itemOrder map[models.Item]int) *FPTree {
	tree := NewFPTree()
	
	for _, transaction := range dataset {
		itemsWithPositions := make([]struct {
			Item     models.Item
			Position int
		}, 0, len(transaction))
		
		for _, item := range transaction {
			if _, exists := frequentItems[item]; exists {
				itemsWithPositions = append(itemsWithPositions, struct {
					Item     models.Item
					Position int
				}{
					Item:     item,
					Position: itemOrder[item],
				})
			}
		}
		
		sort.Slice(itemsWithPositions, func(i, j int) bool {
			return itemsWithPositions[i].Position < itemsWithPositions[j].Position
		})
		
		filteredItems := make([]models.Item, 0, len(itemsWithPositions))
		seen := make(map[models.Item]bool)
		
		for _, ip := range itemsWithPositions {
			if !seen[ip.Item] {
				filteredItems = append(filteredItems, ip.Item)
				seen[ip.Item] = true
			}
		}
		
		if len(filteredItems) > 0 {
			fp.insertItemsIntoTree(filteredItems, tree, 1)
		}
	}
	
	return tree
}

func (fp *FPGrowth) insertItemsIntoTree(items []models.Item, tree *FPTree, count int) {
	if len(items) == 0 {
		return
	}
	
	currentNode := tree.Root
	
	for _, item := range items {
		if child, exists := currentNode.Children[item]; exists {
			child.Count += count
			currentNode = child
		} else {
			newNode := NewFPNode(item, currentNode)
			newNode.Count = count
			currentNode.Children[item] = newNode
			
			if prevNode, exists := tree.HeaderMap[item]; exists {
				newNode.NodeLink = prevNode.NodeLink
				prevNode.NodeLink = newNode
			} else {
				tree.HeaderMap[item] = newNode
			}
			
			currentNode = newNode
		}
	}
}


func (fp *FPGrowth) mineOptimizedFPTree(
	tree *FPTree,
	suffix []models.Item,
	minCount int,
	dataset models.Dataset,
	resultMap map[string]models.ItemSet,
	maxLength int,
) {
	if len(suffix) >= maxLength {
		return
	}
	
	for item, node := range tree.HeaderMap {
		newSuffix := make([]models.Item, len(suffix)+1)
		newSuffix[0] = item
		copy(newSuffix[1:], suffix)
		
		count := 0
		for n := node; n != nil; n = n.NodeLink {
			count += n.Count
		}
		
		if count >= minCount {
			support := float64(count) / float64(len(dataset))
			
			sort.Slice(newSuffix, func(i, j int) bool {
				return string(newSuffix[i]) < string(newSuffix[j])
			})
			
			key := fp.itemsetToKey(newSuffix)
			
			resultMap[key] = models.ItemSet{
				Items:   newSuffix,
				Support: support,
			}
			
			conditionalTree := fp.buildConditionalFPTreeOptimized(tree, item, minCount)
			
			if len(conditionalTree.HeaderMap) > 0 {
				fp.mineOptimizedFPTree(conditionalTree, newSuffix, minCount, dataset, resultMap, maxLength)
			}
		}
	}
}


func (fp *FPGrowth) itemsetToKey(items []models.Item) string {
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


func (fp *FPGrowth) buildConditionalFPTreeOptimized(tree *FPTree, targetItem models.Item, minCount int) *FPTree {
	pathCounts := make(map[string]int)
	
	for node := tree.HeaderMap[targetItem]; node != nil; node = node.NodeLink {
		if node.Count == 0 {
			continue
		}
		

		prefixPath := make([]models.Item, 0)
		for parent := node.Parent; parent != nil && parent.Parent != nil; parent = parent.Parent {
			prefixPath = append(prefixPath, parent.Item)
		}
		
		if len(prefixPath) > 0 {
			for i, j := 0, len(prefixPath)-1; i < j; i, j = i+1, j-1 {
				prefixPath[i], prefixPath[j] = prefixPath[j], prefixPath[i]
			}
			
			pathKey := fp.pathToKey(prefixPath)
			pathCounts[pathKey] += node.Count
		}
	}
	
	itemCounts := make(map[models.Item]int)
	for pathStr, count := range pathCounts {
		items := fp.pathFromKey(pathStr)
		for _, item := range items {
			itemCounts[item] += count
		}
	}
	
	frequentItems := make(map[models.Item]bool)
	for item, count := range itemCounts {
		if count >= minCount {
			frequentItems[item] = true
		}
	}
	
	conditionalTree := NewFPTree()
	
	for pathStr, count := range pathCounts {
		items := fp.pathFromKey(pathStr)
		
		filteredItems := make([]models.Item, 0, len(items))
		for _, item := range items {
			if frequentItems[item] {
				filteredItems = append(filteredItems, item)
			}
		}
		
		if len(filteredItems) > 0 {
			fp.insertItemsIntoTree(filteredItems, conditionalTree, count)
		}
	}
	
	return conditionalTree
}


func (fp *FPGrowth) pathToKey(path []models.Item) string {
	var sb strings.Builder
	for _, item := range path {
		sb.WriteString(string(item))
		sb.WriteString(",")
	}
	return sb.String()
}


func (fp *FPGrowth) pathFromKey(key string) []models.Item {
	if key == "" {
		return []models.Item{}
	}
	
	parts := strings.Split(key, ",")
	result := make([]models.Item, 0, len(parts))
	
	for _, part := range parts {
		if part != "" {
			result = append(result, models.Item(part))
		}
	}
	
	return result
}


func (fp *FPGrowth) GenerateRules(dataset models.Dataset, frequentItemsets []models.ItemSet, minConfidence float64) []models.Rule {
	apriori := &Apriori{}
	return apriori.GenerateRules(dataset, frequentItemsets, minConfidence)
} 