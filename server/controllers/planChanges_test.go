package controllers

import (
	"encoding/json"
	"github.com/akhilrex/hammond/db"
	"github.com/akhilrex/hammond/service"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestPlanHistoryAndDeletion(t *testing.T) {
	old := db.DB
	g, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "rates.sqlite")), &gorm.Config{DisableForeignKeyConstraintWhenMigrating: true})
	if err != nil {
		t.Fatal(err)
	}
	db.DB = g
	defer func() { db.DB = old; sql, _ := g.DB(); sql.Close() }()
	if err = g.AutoMigrate(&db.User{}, &db.Vehicle{}, &db.UserVehicle{}, &db.Expense{}, &db.RecurringCost{}, &db.CostRate{}, &db.CostBooking{}, &db.FinancingTerms{}, &db.FinancingCalculation{}); err != nil {
		t.Fatal(err)
	}
	u := db.User{Currency: "EUR", Email: "a@example.test"}
	v := db.Vehicle{Nickname: "Auto"}
	create := func(x any) {
		if err := g.Create(x).Error; err != nil {
			t.Fatal(err)
		}
	}
	create(&u)
	create(&v)
	create(&db.UserVehicle{UserID: u.ID, VehicleID: v.ID, IsOwner: true})
	router := gin.New()
	router.Use(func(c *gin.Context) { c.Set("userId", u.ID); c.Set("userModel", u); c.Next() })
	RegisterRecurringCostController(router.Group("/api"))
	call := func(method, path, body string, status int) string {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(method, "/api/recurring-costs"+path, strings.NewReader(body)))
		if w.Code != status {
			t.Fatalf("%s %s: %d %s", method, path, w.Code, w.Body.String())
		}
		return w.Body.String()
	}
	raw := call("POST", "", "{\"vehicleId\":\""+v.ID+"\",\"title\":\"Auto\",\"category\":\"Versicherung\",\"startDate\":\"2025-04-01\",\"amountCents\":15000,\"intervalMonths\":1,\"alreadyRecorded\":0,\"rates\":[{\"fromMonth\":\"2026-01\",\"amountCents\":17000},{\"fromMonth\":\"2026-06\",\"amountCents\":20000}]}", 201)
	var p db.RecurringCost
	if err = json.Unmarshal([]byte(raw), &p); err != nil || p.ID == "" {
		t.Fatal(raw)
	}
	path := "/" + p.ID
	book := func(month time.Month, n int) {
		got, e := service.BookRecurringCosts(u.ID, time.Date(2026, month, 2, 12, 0, 0, 0, time.Local))
		if e != nil || got != n {
			t.Fatal(got, e)
		}
	}
	book(6, 15)
	call("PUT", path+"/rates", `{"fromMonth":"2026-06","amountCents":12300}`, 409)
	call("PUT", path+"/rates", `{"fromMonth":"2026-07","amountCents":12300}`, 204)
	book(7, 1)
	book(7, 0)
	var plans []costView
	if err = json.Unmarshal([]byte(call("GET", "", "", 200)), &plans); err != nil || len(plans) != 1 || plans[0].BookedCents != 252300 {
		t.Fatal(plans, err)
	}
	create(&db.Expense{VehicleID: v.ID, UserID: u.ID, Source: "API", Amount: 10})
	var first db.Expense
	if err = g.Where("source=?", "RecurringCost").Order("date").First(&first).Error; err != nil {
		t.Fatal(err)
	}
	if err = g.Where("expense_id=?", first.ID).Delete(&db.CostBooking{}).Error; err != nil {
		t.Fatal(err)
	}
	var preview struct {
		Token string
		Items []deletionItem
	}
	if err = json.Unmarshal([]byte(call("GET", path+"/deletion", "", 200)), &preview); err != nil || len(preview.Items) != 16 {
		t.Fatal(preview, err)
	}
	call("DELETE", path, `{"token":"wrong"}`, 409)
	if !preview.Items[0].Legacy || preview.Items[0].ID != first.ID {
		t.Fatal(preview.Items)
	}
	call("DELETE", path, `{"token":"`+preview.Token+`","legacyIds":["`+first.ID+`"]}`, 204)
	var remaining []db.Expense
	if err = g.Find(&remaining).Error; err != nil || len(remaining) != 1 || remaining[0].Source != "API" {
		t.Fatal(remaining, err)
	}
	book(8, 0)
}
