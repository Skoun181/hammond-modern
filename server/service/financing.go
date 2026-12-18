package service

import (
 "errors"
 "math"
 "time"
 "github.com/akhilrex/hammond/db"
 "gorm.io/gorm"
)
var ErrFinancingTerms = errors.New("Ungültige Finanzierungsdaten oder bereits festgeschriebene Anzahlung")
func ValidFinancingTerms(t db.FinancingTerms,now time.Time)bool{
 if t.DownPaymentCents<0||t.DownPaymentCents>100000000{return false}
 if t.DownPaymentCents>0{
  d,err:=time.Parse("2006-01-02",t.DownPaymentDate)
  if err!=nil||d.Year()<1900||t.DownPaymentDate>now.Format("2006-01-02"){return false}
 }else if t.DownPaymentDate!=""||t.AlreadyRecorded{return false}
 if t.PrincipalCents!=nil&&(*t.PrincipalCents<=0||*t.PrincipalCents>100000000){return false}
 for _,r:=range []*int{t.NominalBps,t.EffectiveBps}{if r!=nil&&(*r<0||*r>10000){return false}}
 if c:=t.Calculation;c!=nil{
  if c.MonthlyRatePPM!=nil&&(*c.MonthlyRatePPM<0||*c.MonthlyRatePPM>100000){return false}
  if c.FirstInterestCents!=nil&&(*c.FirstInterestCents<0||*c.FirstInterestCents>100000000){return false}
 }
 return true
}
// Caller owns transaction. Metadata and expense commit together.
func SaveFinancingTerms(tx *gorm.DB,plan db.RecurringCost,user db.User,t db.FinancingTerms,now time.Time)error{
 if plan.ID==""||plan.OwnerUserID!=user.ID||plan.Category!="Finanzierung"||!ValidFinancingTerms(t,now){return ErrFinancingTerms}
 t.PlanID=plan.ID
 var old db.FinancingTerms
 err:=tx.Where("plan_id = ?",plan.ID).First(&old).Error
 exists:=err==nil
 if err!=nil&&!errors.Is(err,gorm.ErrRecordNotFound){return err}
 if exists&&old.DownPaymentCents>0&&(old.DownPaymentCents!=t.DownPaymentCents||old.DownPaymentDate!=t.DownPaymentDate||old.AlreadyRecorded!=t.AlreadyRecorded){return ErrFinancingTerms}
 if exists{
  if err=tx.Model(&db.FinancingTerms{}).Where("plan_id = ?",plan.ID).Select("down_payment_cents","down_payment_date","already_recorded","principal_cents","nominal_bps","effective_bps").Updates(&t).Error;err!=nil{return err}
 }else if err=tx.Create(&t).Error;err!=nil{return err}
 // Replace only the calculation settings, never the installment progress.
 if err=tx.Where("plan_id = ?",plan.ID).Delete(&db.FinancingCalculation{}).Error;err!=nil{return err}
 if t.Calculation!=nil&&(t.Calculation.MonthlyRatePPM!=nil||t.Calculation.FirstInterestCents!=nil){
  calculation:=*t.Calculation
  calculation.PlanID=plan.ID
  if err=tx.Create(&calculation).Error;err!=nil{return err}
 }
 if old.DownPaymentCents>0||t.DownPaymentCents==0||t.AlreadyRecorded{return nil}
 d,err:=time.ParseInLocation("2006-01-02",t.DownPaymentDate,time.Local)
 if err!=nil{return err}
 exp:=db.Expense{VehicleID:plan.VehicleID,UserID:user.ID,Amount:float32(t.DownPaymentCents)/100,Currency:plan.Currency,DistanceUnit:user.DistanceUnit,Date:time.Date(d.Year(),d.Month(),d.Day(),12,0,0,0,time.Local),ExpenseType:"Finanzierung",Comments:plan.Title+" – einmalige Anzahlung (Sollbuchung)",Source:"FinancingDownPayment"}
 if err=tx.Create(&exp).Error;err!=nil{return err}
 return tx.Create(&db.CostBooking{ExpenseID:exp.ID,PlanID:plan.ID}).Error
}
// Constant nominal annual rate / 12, end-of-month payments; no special
// repayments, fees or actual bank settlement. APR is informational.
func FinancingSummary(p db.RecurringCost,t *db.FinancingTerms)(total,creditCost,balance *int64){
 if p.Category!="Finanzierung"||p.Installments<1||p.Installments>600{return}
 var sum int64
 for i:=0;i<p.Installments;i++{sum+=CostAmount(p,i)}
 all:=sum
 if t!=nil{all+=t.DownPaymentCents}
 total=&all
 if t==nil||t.PrincipalCents==nil{return}
 cost:=sum-*t.PrincipalCents
 creditCost=&cost
 if p.IntervalMonths!=1{return}
 rate:=float64(-1)
 if t.NominalBps!=nil{rate=float64(*t.NominalBps)/120000}
 if t.Calculation!=nil&&t.Calculation.MonthlyRatePPM!=nil{rate=float64(*t.Calculation.MonthlyRatePPM)/1000000}
 if rate<0{return}
 // The calculated interest is rounded to cents at EACH installment.
 // The optional first-interest value and monthly rate are taken from
 // the user's bank schedule, not inferred from the APR or down payment.
 b:=*t.PrincipalCents
 for i:=0;i<p.Generated&&i<p.Installments;i++{
  interest:=math.Round(float64(b)*rate)
  if i==0&&t.Calculation!=nil&&t.Calculation.FirstInterestCents!=nil{interest=float64(*t.Calculation.FirstInterestCents)}
  if math.IsInf(interest,0)||math.IsNaN(interest)||interest>1e15{return}
  b+=int64(interest)-CostAmount(p,i)
  if b<0{b=0}
  if b>1000000000000000{return}
 }
 balance=&b
 return
}
