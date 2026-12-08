package controllers

import (
	"context"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

var (
	receiptDate       = regexp.MustCompile(`\b(\d{1,2})\s*[./-]\s*(\d{1,2})\s*[./-]\s*(\d{4}|\d{2})\b`)
	receiptNumber     = regexp.MustCompile(`\b\d{1,5}(?:[.,]\s*\d{1,3})?\b`)
	receiptQuantity   = regexp.MustCompile(`(?i)\b(\d{1,3}(?:\s*[.,]\s*\d{1,3})?)\s*(?:l[i1l]ter|litres?|l)\b`)
	receiptUnitPrice  = regexp.MustCompile(`(?i)\b(\d\s*[.,]\s*\d{2,3})\s*(?:(?:E[UIO]R|F[UIO]?R|€)\s*[/47|!"“”'’]?\s*A?|/\s*)(?:l[i1l]ter|litre|l)\b`)
	receiptPriceLabel = regexp.MustCompile(`(?i)\b(?:einzelpreis|literpreis|preis\s*/\s*l)\b`)
	receiptTotal      = regexp.MustCompile(`(?i)^\s*(?:gesamt(?:betrag)?|summe|total|zu zahlen|betrag|ec-karte|visa|mastercard)\b`)
	receiptNonTotal   = regexp.MustCompile(`(?i)^\s*(?:summe|gesamt(?:betrag)?|total|betrag)\s+(?:netto|mwst|ust)\b`)
	receiptCurrency   = regexp.MustCompile(`(?i)\bEUR\b|€`)
	receiptMoney      = regexp.MustCompile(`(?i)\b(\d{1,4}[.,]\s*\d{2})(?:\b|[A-Z]{1,2}\b)`)
	receiptMoneyOnly  = regexp.MustCompile(`(?i)^\s*(?:EUR\s*|€\s*)?(\d{1,4}[.,]\s*\d{2})(?:\s*(?:EUR|€|[A-Z]{1,2}|[^\pL\d\s]+))*\s*$`)
	receiptStation    = regexp.MustCompile(`(?i)\b(hem|aral|shell|esso|jet|totalenergies|avia|star|bft|orlen|tankstelle)\b`)
	receiptTown       = regexp.MustCompile(`\b\d{5}[ \t]+([\p{Lu}][\pL\pM'-]+(?:[ \t]+[\pL\pM'-]{2,}){0,3})`)
	receiptBrandHint  = regexp.MustCompile(`(?i)\b(?:www|card|flottenkarte)\b|[.\-]\s*(?:de|com)\b|\.[a-z]{2,3}/`)
	receiptFuel       = regexp.MustCompile(`(?i)\b(super(?:[ \t-]*(?:plus|e[ \t-]*(?:10|5)))?|premium[ \t-]+diesel|diesel|benzin|e[ \t-]*(?:10|5|85)|hvo[ \t-]*100|lpg|cng|adblue)\b`)
	receiptFuelSpaces = strings.NewReplacer(" ", "", "-", "", "\t", "")
)

type receiptReading struct {
	dates                             []string
	amounts                           map[float64]int
	labelledDate, station, fuel       string
	town, brand                       string
	quantity, price, fuelTotal, total float64
}

func receiptFloat(s string) float64 {
	value, _ := strconv.ParseFloat(strings.Replace(strings.Join(strings.Fields(s), ""), ",", ".", 1), 64)
	return value
}

func receiptLineDate(line string) string {
	match := receiptDate.FindStringSubmatch(line)
	if match == nil {
		return ""
	}
	day, _ := strconv.Atoi(match[1])
	month, _ := strconv.Atoi(match[2])
	year, _ := strconv.Atoi(match[3])
	if len(match[3]) == 2 {
		year += 2000
	}
	date := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
	if date.Year() != year || int(date.Month()) != month || date.Day() != day || year < 2000 || year > time.Now().Year()+1 {
		return ""
	}
	return date.Format("2006-01-02")
}

func receiptFuelName(value string) string {
	switch receiptFuelSpaces.Replace(strings.ToLower(value)) {
	case "supere10", "e10":
		return "Super E10"
	case "supere5", "e5":
		return "Super E5"
	case "superplus":
		return "Super Plus"
	case "premiumdiesel":
		return "Premium-Diesel"
	case "adblue":
		return "AdBlue"
	case "lpg", "cng", "hvo100", "e85":
		return strings.ToUpper(receiptFuelSpaces.Replace(value))
	default:
		return strings.ToUpper(value[:1]) + strings.ToLower(value[1:])
	}
}

func receiptLineAmount(line string) float64 {
	matches := receiptMoney.FindAllStringSubmatch(line, -1)
	if len(matches) > 0 {
		return receiptFloat(matches[len(matches)-1][1])
	}
	return 0
}

func readReceiptText(text string) receiptReading {
	reading := receiptReading{amounts: make(map[float64]int)}
	var fuelLine, quantityLine, priceLine = -10, -20, -20
	lines := strings.FieldsFunc(text, func(r rune) bool { return r == '\n' || r == '\r' })
	for index, line := range lines {
		line = strings.TrimSpace(line)
		lower := strings.ToLower(line)
		if strings.Contains(lower, "datum") || strings.Contains(line, ".") {
			if date := receiptLineDate(line); date != "" {
				reading.dates = append(reading.dates, date)
				if reading.labelledDate == "" && strings.Contains(lower, "datum") {
					reading.labelledDate = date
				}
			}
		}
		if index < 12 && reading.town == "" {
			if match := receiptTown.FindStringSubmatch(line); match != nil {
				reading.town = match[1]
			}
		}
		if match := receiptStation.FindStringSubmatch(line); match != nil {
			brandHint := receiptBrandHint.MatchString(line)
			if index < 12 && reading.station == "" && len(line) < 80 && !brandHint &&
				!strings.Contains(lower, "coupon") && !strings.Contains(lower, "fax") {
				reading.station = line
				if strings.EqualFold(match[1], "hem") {
					reading.station = "HEM Tankstelle"
				}
			}
			if reading.brand == "" && brandHint && !strings.EqualFold(match[1], "tankstelle") {
				reading.brand = match[1]
			}
		}

		// Remove the price per litre before looking for a printed line amount.
		amountLine := receiptUnitPrice.ReplaceAllString(line, "")
		if reading.quantity == 0 {
			if match := receiptQuantity.FindStringSubmatch(amountLine); match != nil {
				if value := receiptFloat(match[1]); value > 0 && value < 500 {
					reading.quantity, quantityLine = value, index
				}
			}
		}
		if reading.price == 0 {
			var value float64
			if match := receiptUnitPrice.FindStringSubmatch(line); match != nil {
				value = receiptFloat(match[1])
			} else if label := receiptPriceLabel.FindStringIndex(line); label != nil {
				value = receiptFloat(receiptNumber.FindString(line[label[1]:]))
			}
			if value >= 0.5 && value <= 5 {
				reading.price, priceLine = value, index
			}
		}
		if reading.fuel == "" {
			if match := receiptFuel.FindString(line); match != "" {
				reading.fuel, fuelLine = receiptFuelName(match), index
				if receiptCurrency.MatchString(amountLine) {
					reading.fuelTotal = receiptLineAmount(receiptQuantity.ReplaceAllString(amountLine, ""))
				}
			}
		}
		if reading.total == 0 && receiptTotal.MatchString(line) && !receiptNonTotal.MatchString(line) {
			reading.total = receiptLineAmount(line)
		}
		if match := receiptMoneyOnly.FindStringSubmatch(line); match != nil {
			reading.amounts[receiptFloat(match[1])]++
		}
	}
	// A branded offer in the footer can also contain a fuel name.
	if reading.fuelTotal == 0 && math.Abs(float64(fuelLine-quantityLine)) > 4 && math.Abs(float64(fuelLine-priceLine)) > 4 {
		reading.fuel = ""
	}
	return reading
}

func receiptProduct(quantity, price float64) float64 {
	return math.Round(quantity*price*100) / 100
}

func receiptNumbers(readings []receiptReading) (quantity, price, total float64, estimated bool) {
	var hasQuantity, hasPrice bool
	var fuelTotal, printedTotal float64
	for _, reading := range readings {
		hasQuantity = hasQuantity || reading.quantity > 0
		hasPrice = hasPrice || reading.price > 0
		if fuelTotal == 0 {
			fuelTotal = reading.fuelTotal
		}
		if printedTotal == 0 {
			printedTotal = reading.total
		}
	}

	// Combine values from different OCR passes only when a printed amount verifies the pair.
	var bestScore int
	var bestEstimated bool
	for i, volume := range readings {
		if volume.quantity == 0 {
			continue
		}
		for j, unitPrice := range readings {
			if unitPrice.price == 0 {
				continue
			}
			amount := receiptProduct(volume.quantity, unitPrice.price)
			if amount <= 0 {
				continue
			}
			score := 0
			if i == j && fuelTotal == 0 {
				score = 1
			}
			for _, reading := range readings {
				if reading.fuelTotal == amount {
					score = 6
					break
				}
				if fuelTotal == 0 && reading.total == amount {
					score = 4
				}
				if fuelTotal == 0 && score < 2 && reading.amounts[amount] >= 2 {
					score = 2
				}
			}
			estimated := score < 4
			if score > 1 && i == j {
				score++
			}
			if score > bestScore {
				bestScore = score
				bestEstimated = estimated
				quantity, price, total = volume.quantity, unitPrice.price, amount
			}
		}
	}
	if bestScore > 0 {
		return quantity, price, total, bestEstimated
	}

	// Keep independently recognized fields when only one fuel figure was legible.
	if !hasQuantity || !hasPrice {
		for _, reading := range readings {
			if reading.quantity > 0 || reading.price > 0 {
				quantity, price = reading.quantity, reading.price
				break
			}
		}
	}
	if fuelTotal > 0 {
		return quantity, price, fuelTotal, false
	}
	return quantity, price, printedTotal, false
}

func parseReceipt(texts ...string) gin.H {
	fields := gin.H{"date": "", "fillingStation": "", "fuelSubType": "", "fuelQuantity": nil, "perUnitPrice": nil, "totalAmount": nil, "amountEstimated": false}
	readings := make([]receiptReading, 0, len(texts))
	var town, brand string
	dateCounts := make(map[string]int)
	labelledDates := make(map[string]bool)
	for _, text := range texts {
		reading := readReceiptText(text)
		readings = append(readings, reading)
		for _, date := range reading.dates {
			dateCounts[date]++
		}
		if reading.labelledDate != "" {
			labelledDates[reading.labelledDate] = true
		}
		if town == "" {
			town = reading.town
		}
		if brand == "" {
			brand = reading.brand
		}
		if fields["fillingStation"] == "" {
			fields["fillingStation"] = reading.station
		}
		if fields["fuelSubType"] == "" {
			fields["fuelSubType"] = reading.fuel
		}
	}
	var date string
	for _, reading := range readings {
		for _, candidate := range reading.dates {
			if dateCounts[candidate] > dateCounts[date] ||
				dateCounts[candidate] == dateCounts[date] && labelledDates[candidate] && !labelledDates[date] {
				date = candidate
			}
		}
	}
	fields["date"] = date
	quantity, price, total, estimated := receiptNumbers(readings)
	if fields["fillingStation"] == "" && (town != "" || brand != "") && (quantity > 0 && price > 0 || fields["fuelSubType"] != "") {
		station := strings.TrimSpace("Tankstelle " + town)
		if brand != "" {
			if len(brand) <= 3 {
				brand = strings.ToUpper(brand)
			} else {
				brand = strings.ToUpper(brand[:1]) + strings.ToLower(brand[1:])
			}
			station = brand + " " + station
		}
		fields["fillingStation"] = station
	}
	if quantity > 0 {
		fields["fuelQuantity"] = quantity
	}
	if price > 0 {
		fields["perUnitPrice"] = price
	}
	if total > 0 {
		fields["totalAmount"] = total
	}
	fields["amountEstimated"] = estimated
	return fields
}

func RegisterReceiptController(router *gin.RouterGroup) {
	router.POST("/receipts/recognize", func(c *gin.Context) {
		const maxSize = 12 << 20
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 13<<20)
		file, err := c.FormFile("file")
		if err != nil || file.Size <= 0 || file.Size > maxSize {
			c.JSON(400, gin.H{"error": "Bitte ein JPEG, PNG oder PDF bis 12 MB auswählen"})
			return
		}
		f, err := file.Open()
		if err != nil {
			c.JSON(400, gin.H{"error": "Bild konnte nicht gelesen werden"})
			return
		}
		defer f.Close()
		head := make([]byte, 512)
		n, _ := io.ReadFull(f, head)
		mime := http.DetectContentType(head[:n])
		suffix := ".png"
		switch mime {
		case "image/jpeg":
			suffix = ".jpg"
		case "application/pdf":
			suffix = ".pdf"
		case "image/png":
		default:
			c.JSON(415, gin.H{"error": "Nur JPEG, PNG und PDF unterstützt"})
			return
		}

		tempDir, err := os.MkdirTemp("", "hammond-bon-*")
		if err != nil {
			c.Status(500)
			return
		}
		defer os.RemoveAll(tempDir)
		input, err := os.Create(filepath.Join(tempDir, "input"+suffix))
		if err != nil {
			c.Status(500)
			return
		}
		if _, err = input.Write(head[:n]); err == nil {
			_, err = io.Copy(input, io.LimitReader(f, maxSize-int64(n)))
		}
		closeErr := input.Close()
		if err != nil || closeErr != nil {
			c.JSON(500, gin.H{"error": "Beleg konnte nicht verarbeitet werden"})
			return
		}

		ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
		defer cancel()
		var fields gin.H
		var message string
		if mime == "application/pdf" {
			fields, message = scanReceiptPDF(ctx, input.Name(), tempDir)
		} else {
			fields, message = scanReceiptImage(ctx, input.Name(), tempDir)
		}
		if message != "" {
			c.JSON(422, gin.H{"error": message})
			return
		}
		c.JSON(200, gin.H{"suggestions": fields, "notice": "Erkannte Daten und Kraftstoffbetrag anhand des Originalbons prüfen. Die Datei wird nach der Verarbeitung gelöscht."})
	})
}
