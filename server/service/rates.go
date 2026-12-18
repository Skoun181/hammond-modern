package service

import (
	"github.com/akhilrex/hammond/db"
	"gorm.io/gorm"
	"time"
)

func LoadRates(tx *gorm.DB, p *db.RecurringCost) error {
	return tx.Where("plan_id = ?", p.ID).Order("from_month").Find(&p.Rates).Error
}

// A change applies to the first regular payment due in or after its month.
func ValidRate(p db.RecurringCost, r db.CostRate) bool {
	month, err := time.Parse("2006-01", r.FromMonth)
	if err != nil || r.AmountCents < 1 || r.AmountCents > 100000000 || p.Stopped {
		return false
	}
	start, err := CostDue(p, 0)
	if err != nil || r.FromMonth < start.Format("2006-01") {
		return false
	}
	delta := (month.Year()-start.Year())*12 + int(month.Month()-start.Month())
	index := (delta + p.IntervalMonths - 1) / p.IntervalMonths
	if index < p.Generated || index >= 12000 {
		return false
	}
	if p.Installments == 0 {
		return true
	}
	return index < p.Installments && (p.FinalCents == nil || index < p.Installments-1)
}
