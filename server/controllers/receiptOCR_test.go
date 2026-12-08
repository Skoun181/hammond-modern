package controllers

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"testing"
)

func near(t *testing.T, field string, actual interface{}, want float64) {
	t.Helper()
	value, ok := actual.(float64)
	if !ok || math.Abs(value-want) > 0.001 {
		t.Errorf("%s = %v, want %.3f", field, actual, want)
	}
}

func TestParseReceiptGermanSample(t *testing.T) {
	fields := parseReceipt("Shell Tankstelle\n17.11.2026 18:22\nSuper E10\n42,00 L x 1,830 EUR/L\nGesamtbetrag 76,86 EUR")
	if fields["date"] != "2026-11-17" {
		t.Errorf("date: %v", fields["date"])
	}
	if fields["fillingStation"] != "Shell Tankstelle" {
		t.Errorf("station: %v", fields["fillingStation"])
	}
	if fields["fuelSubType"] != "Super E10" {
		t.Errorf("fuel type: %v", fields["fuelSubType"])
	}
	near(t, "fuelQuantity", fields["fuelQuantity"], 42)
	near(t, "perUnitPrice", fields["perUnitPrice"], 1.83)
	near(t, "totalAmount", fields["totalAmount"], 76.86)
}

func TestParseReceiptHEMMixedShopping(t *testing.T) {
	fields := parseReceipt("HEM Tankstelle\n41,00 Liter SAULENNUMMER 6\nSuper 76,63 EUR\n1,869 EUR/Liter\nDPG Red Bull 3,00 EUR\nDatum 15.11.2026\nBetrag 78,24 EUR\nTOTAL 78,24 EUR")
	if fields["date"] != "2026-11-15" {
		t.Errorf("date: %v", fields["date"])
	}
	near(t, "fuelQuantity", fields["fuelQuantity"], 41)
	near(t, "perUnitPrice", fields["perUnitPrice"], 1.869)
	near(t, "totalAmount", fields["totalAmount"], 76.63)
	if fields["amountEstimated"] != false {
		t.Errorf("expected printed fuel amount: %v", fields)
	}
}

func TestParseReceiptWithoutValues(t *testing.T) {
	fields := parseReceipt("Danke fuer Ihren Einkauf")
	if fields["fuelQuantity"] != nil || fields["totalAmount"] != nil || fields["perUnitPrice"] != nil {
		t.Fatalf("unexpected guessed values: %v", fields)
	}
}

func TestParseReceiptJETChoosesNumbersThatMatchPrintedFuelAmount(t *testing.T) {
	fields := parseReceipt(
		"JET Tankstelle Musterstadt\n33,45 Liter #\nSuper 02 * EUR 69,17*A\n1,799 EUR / Liter\nSumme EUR 69,17\nSumme Netto EUR 58,13\n14.10.2024 10:34:12",
		"38, 45 L1ter #\nDatum 14. 10. 25 10:34 Uhr",
	)
	if fields["date"] != "2025-10-14" || fields["fillingStation"] != "JET Tankstelle Musterstadt" || fields["fuelSubType"] != "Super" {
		t.Errorf("unexpected receipt details: %v", fields)
	}
	near(t, "fuelQuantity", fields["fuelQuantity"], 38.45)
	near(t, "perUnitPrice", fields["perUnitPrice"], 1.799)
	near(t, "totalAmount", fields["totalAmount"], 69.17)
}

func TestParseReceiptSkipsConflictingFuelFigures(t *testing.T) {
	fields := parseReceipt("33,45 L\nSuper EUR 69,17\n1,799 EUR/L\nSumme 88,99 EUR")
	if fields["fuelQuantity"] != nil || fields["perUnitPrice"] != nil {
		t.Errorf("conflicting fuel figures were accepted: %v", fields)
	}
	near(t, "totalAmount", fields["totalAmount"], 69.17)
}

func TestParseFadedReceiptUsesRepeatedDateAndStationDetails(t *testing.T) {
	fields := parseReceipt("Tankslei!e Musterort\n12345 Musterort\n38,45 Liter #\nSuper EUR 69, 17%4\n1,799 EUR! Liter\nDatum 15.10.25\nAnmeldezeit 14.10.2025\nAbmeldezeit 14.10.2025\nmit der JET Card")
	if fields["date"] != "2025-10-14" || fields["fillingStation"] != "JET Tankstelle Musterort" {
		t.Errorf("unexpected receipt details: %v", fields)
	}
	near(t, "fuelQuantity", fields["fuelQuantity"], 38.45)
	near(t, "perUnitPrice", fields["perUnitPrice"], 1.799)
	near(t, "totalAmount", fields["totalAmount"], 69.17)
}

func TestParseReceiptCalculatesFuelAmountWithoutPrintedLineAmount(t *testing.T) {
	fields := parseReceipt("Super E5\n42,00 Liter\n1,830 EUR/Liter\nGesamtbetrag 79,86 EUR")
	near(t, "totalAmount", fields["totalAmount"], 76.86)
	if fields["amountEstimated"] != true {
		t.Errorf("expected calculated fuel amount: %v", fields)
	}
}

func TestReceiptPaperBounds(t *testing.T) {
	img := image.NewGray(image.Rect(0, 0, 300, 400))
	draw.Draw(img, img.Bounds(), image.NewUniform(color.Gray{Y: 40}), image.Point{}, draw.Src)
	paper := image.Rect(90, 50, 210, 390)
	draw.Draw(img, paper, image.NewUniform(color.Gray{Y: 215}), image.Point{}, draw.Src)
	draw.Draw(img, image.Rect(10, 10, 60, 45), image.NewUniform(color.White), image.Point{}, draw.Src)
	if bounds := locateReceiptPaper(img).bounds; !paper.In(bounds) || bounds.Dx() > 140 || bounds.Dy() > 360 {
		t.Errorf("paper bounds = %v, want crop around %v", bounds, paper)
	}
	draw.Draw(img, img.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	if bounds := locateReceiptPaper(img).bounds; bounds != img.Bounds() {
		t.Errorf("edge-to-edge paper should retain the original bounds, got %v", bounds)
	}
}

func TestReceiptInkBoundsTrimsScannedPage(t *testing.T) {
	img := image.NewGray(image.Rect(0, 0, 300, 400))
	draw.Draw(img, img.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	ink := image.Rect(30, 40, 135, 250)
	draw.Draw(img, ink, image.NewUniform(color.Gray{Y: 165}), image.Point{}, draw.Src)
	img.SetGray(270, 350, color.Gray{})
	if bounds := receiptInkBounds(img); !ink.In(bounds) || bounds.Dx() > 130 || bounds.Dy() > 235 {
		t.Errorf("ink bounds = %v, want crop around %v", bounds, ink)
	}
}
