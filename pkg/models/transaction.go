package models


type Item string

type Transaction []Item

type Dataset []Transaction

type Rule struct {
	Antecedent []Item  
	Consequent []Item  
	Support    float64 
	Confidence float64 
	Lift       float64 
}

type ItemSet struct {
	Items   []Item
	Support float64
} 