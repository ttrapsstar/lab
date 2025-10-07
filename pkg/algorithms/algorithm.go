package algorithms

import (
	"association-rules/pkg/models"
)


type AssociationRulesAlgorithm interface {
	FindFrequentItemsets(dataset models.Dataset, minSupport float64) []models.ItemSet
	
	GenerateRules(dataset models.Dataset, frequentItemsets []models.ItemSet, minConfidence float64) []models.Rule
	
	Name() string
} 