package controllers

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/akhilrex/hammond/db"
	"github.com/akhilrex/hammond/service"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"net/http"
)

type deletionItem struct {
	ID     string  `json:"id"`
	Day    string  `json:"day"`
	Amount float32 `json:"amount"`
	Legacy bool    `json:"legacy"`
}

var errPlanConflict = errors.New("Plan oder Buchungen geändert. Bitte neu laden und prüfen.")

func planItems(tx *gorm.DB, p db.RecurringCost) ([]deletionItem, error) {
	var expenses []db.Expense
	err := tx.Where("user_id=? AND vehicle_id=? AND deleted_at IS NULL AND source IN ? AND (id IN (SELECT expense_id FROM cost_bookings WHERE plan_id=?) OR id NOT IN (SELECT expense_id FROM cost_bookings))", p.OwnerUserID, p.VehicleID, []string{"RecurringCost", "FinancingDownPayment"}, p.ID).Order("date,id").Find(&expenses).Error
	if err != nil {
		return nil, err
	}
	var links []db.CostBooking
	if err = tx.Where("plan_id=?", p.ID).Find(&links).Error; err != nil {
		return nil, err
	}
	linked := map[string]bool{}
	for _, l := range links {
		linked[l.ExpenseID] = true
	}
	var terms []db.FinancingTerms
	if err = tx.Where("plan_id=?", p.ID).Find(&terms).Error; err != nil {
		return nil, err
	}
	expected := map[string]int{}
	for i := 0; i < p.Generated; i++ {
		expected[fmt.Sprintf("%s – automatische Sollbuchung, Rate %d (kein Zahlungsnachweis)", p.Title, i+1)] = i
	}
	items := []deletionItem{}
	for _, e := range expenses {
		day := e.Date.Format("2006-01-02")
		if !linked[e.ID] {
			if e.Currency != p.Currency || e.ExpenseType != p.Category || e.CreatedAt.Before(p.CreatedAt) {
				continue
			}
			if e.Source == "RecurringCost" {
				i, ok := expected[e.Comments]
				if !ok {
					continue
				}
				due, err := service.CostDue(p, i)
				if err != nil || due.Format("2006-01-02") != day || float32(service.CostAmount(p, i))/100 != e.Amount {
					continue
				}
			} else if len(terms) != 1 || terms[0].AlreadyRecorded || terms[0].DownPaymentDate != day || float32(terms[0].DownPaymentCents)/100 != e.Amount || e.Comments != p.Title+" – einmalige Anzahlung (Sollbuchung)" {
				continue
			}
		}
		items = append(items, deletionItem{e.ID, day, e.Amount, !linked[e.ID]})
	}
	return items, nil
}

func registerPlanChanges(group *gin.RouterGroup) {
	change := func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20)
		var input struct {
			db.CostRate
			Remove    bool     `json:"remove"`
			Token     string   `json:"token"`
			LegacyIDs []string `json:"legacyIds"`
		}
		if c.Request.Method != "GET" && c.ShouldBindJSON(&input) != nil {
			c.Status(422)
			return
		}
		var preview gin.H
		err := db.DB.Transaction(func(tx *gorm.DB) error {
			var p db.RecurringCost
			if err := tx.Where("id=? AND owner_user_id=? AND deleted_at IS NULL", c.Param("id"), c.GetString("userId")).First(&p).Error; err != nil {
				return err
			}
			allowed, err := service.PlanningAccess(tx, p.OwnerUserID, p.VehicleID)
			if err != nil {
				return err
			}
			if !allowed {
				return errTireVehicle
			}
			if err = service.LoadRates(tx, &p); err != nil {
				return err
			}
			if c.Request.Method == "PUT" {
				r := input.CostRate
				r.PlanID = p.ID
				if input.Remove {
					r.AmountCents = 1
				}
				if !service.ValidRate(p, r) {
					return errPlanConflict
				}
				res := tx.Where("plan_id=? AND from_month=?", p.ID, r.FromMonth).Delete(&db.CostRate{})
				if res.Error != nil {
					return res.Error
				}
				if input.Remove {
					if res.RowsAffected != 1 {
						return errPlanConflict
					}
					return nil
				}
				return tx.Create(&r).Error
			}
			items, err := planItems(tx, p)
			if err != nil {
				return err
			}
			raw, err := json.Marshal([]any{p, items})
			if err != nil {
				return err
			}
			token := fmt.Sprintf("%x", sha256.Sum256(raw))
			if c.Request.Method == "GET" {
				preview = gin.H{"token": token, "items": items}
				return nil
			}
			if token != input.Token {
				return errPlanConflict
			}
			selected := map[string]bool{}
			for _, id := range input.LegacyIDs {
				selected[id] = true
			}
			ids := []string{}
			for _, item := range items {
				if !item.Legacy || selected[item.ID] {
					ids = append(ids, item.ID)
				}
			}
			for len(ids) > 0 {
				n := min(len(ids), 400)
				res := tx.Where("id IN ? AND user_id=? AND vehicle_id=?", ids[:n], p.OwnerUserID, p.VehicleID).Delete(&db.Expense{})
				if res.Error != nil {
					return res.Error
				}
				if res.RowsAffected != int64(n) {
					return errPlanConflict
				}
				ids = ids[n:]
			}
			for _, model := range []any{&db.CostBooking{}, &db.CostRate{}, &db.FinancingCalculation{}, &db.FinancingTerms{}} {
				if err = tx.Where("plan_id=?", p.ID).Delete(model).Error; err != nil {
					return err
				}
			}
			return tx.Delete(&p).Error
		})
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			c.Status(404)
		case errors.Is(err, errTireVehicle):
			c.Status(403)
		case errors.Is(err, errPlanConflict):
			c.JSON(409, gin.H{"error": "Bitte Monat, Betrag und Laufzeit prüfen. Bereits erfasste Raten und Schlussraten sind geschützt. Bei Änderungen bitte neu laden."})
		case err != nil:
			c.JSON(500, gin.H{"error": "Kostenplan konnte nicht verarbeitet werden."})
		case preview != nil:
			c.JSON(200, preview)
		default:
			c.Status(204)
		}
	}
	group.PUT("/:id/rates", change)
	group.GET("/:id/deletion", change)
	group.DELETE("/:id", change)
}
