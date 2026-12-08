package controllers

import (
	"context"
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
)

type receiptPaper struct {
	bounds  image.Rectangle
	corners [4]image.Point
}

func locateReceiptPaper(img image.Image) receiptPaper {
	bounds := img.Bounds()
	step := max(1, (max(bounds.Dx(), bounds.Dy())+359)/360)
	grid := image.Rect(0, 0, (bounds.Dx()+step-1)/step, (bounds.Dy()+step-1)/step)
	paper := image.NewGray(grid)
	for y := range grid.Dy() {
		for x := range grid.Dx() {
			level, _, _, _ := img.At(bounds.Min.X+x*step, bounds.Min.Y+y*step).RGBA()
			if level >= 170*257 {
				paper.Pix[y*paper.Stride+x] = 1
			}
		}
	}

	// Locate a contiguous sheet so bright objects elsewhere do not affect the crop.
	var best receiptPaper
	bestSize := 0
	queue := make([]image.Point, 0, len(paper.Pix))
	neighbors := [...]image.Point{{X: -1}, {X: 1}, {Y: -1}, {Y: 1}}
	for index, mark := range paper.Pix {
		if mark == 0 {
			continue
		}
		start := image.Pt(index%paper.Stride, index/paper.Stride)
		queue = append(queue[:0], start)
		paper.Pix[index] = 0
		component := image.Rectangle{Min: start, Max: start.Add(image.Pt(1, 1))}
		var corners [4]image.Point
		edges := [4]int{math.MaxInt, math.MaxInt, math.MaxInt, math.MaxInt}
		for i := 0; i < len(queue); i++ {
			point := queue[i]
			component = component.Union(image.Rectangle{Min: point, Max: point.Add(image.Pt(1, 1))})
			for k, distance := range [...]int{point.X + point.Y, point.Y - point.X, -point.X - point.Y, point.X - point.Y} {
				if distance < edges[k] {
					edges[k], corners[k] = distance, point
				}
			}
			for _, offset := range neighbors {
				next := point.Add(offset)
				if next.In(grid) && paper.GrayAt(next.X, next.Y).Y != 0 {
					paper.Pix[next.Y*paper.Stride+next.X] = 0
					queue = append(queue, next)
				}
			}
		}
		if len(queue) > bestSize && len(queue)*2 >= component.Dx()*component.Dy() {
			best, bestSize = receiptPaper{component, corners}, len(queue)
		}
	}
	gridArea := grid.Dx() * grid.Dy()
	if bestSize < gridArea/12 || best.bounds.Dx()*best.bounds.Dy() >= gridArea*9/10 {
		return receiptPaper{bounds: bounds}
	}
	crop := image.Rectangle{
		Min: best.bounds.Min.Mul(step).Add(bounds.Min),
		Max: best.bounds.Max.Mul(step).Add(bounds.Min),
	}
	best.bounds = crop.Inset(-step * 2).Intersect(bounds)
	for i, point := range best.corners {
		best.corners[i] = point.Mul(step).Add(bounds.Min)
	}
	return best
}

func alignReceiptPaper(ctx context.Context, input, output string, paper receiptPaper) image.Rectangle {
	distance := func(a, b image.Point) float64 {
		return math.Hypot(float64(a.X-b.X), float64(a.Y-b.Y))
	}
	topLeft, topRight, bottomRight, bottomLeft := paper.corners[0], paper.corners[1], paper.corners[2], paper.corners[3]
	width := int(math.Round((distance(topLeft, topRight) + distance(bottomLeft, bottomRight)) / 2))
	height := int(math.Round((distance(topLeft, bottomLeft) + distance(topRight, bottomRight)) / 2))
	if width < 40 || height < 40 {
		return image.Rectangle{}
	}
	frame := []image.Point{{}, {X: width - 1}, {X: width - 1, Y: height - 1}, {Y: height - 1}}
	var mapping strings.Builder
	for i, source := range paper.corners {
		fmt.Fprintf(&mapping, "%d,%d %d,%d ", source.X, source.Y, frame[i].X, frame[i].Y)
	}
	viewport := fmt.Sprintf("distort:viewport=%dx%d+0+0", width, height)
	if err := exec.CommandContext(ctx, "convert", "-limit", "thread", "2", input, "-virtual-pixel", "white",
		"-define", viewport, "-distort", "Perspective", mapping.String(), "+repage", output).Run(); err != nil {
		return image.Rectangle{}
	}
	return image.Rect(0, 0, width, height)
}

func receiptInkBounds(img image.Image) image.Rectangle {
	bounds := img.Bounds()
	columns, rows := make([]int, bounds.Dx()), make([]int, bounds.Dy())
	total := 0
	for y := range rows {
		for x := range columns {
			gray, _, _, _ := img.At(bounds.Min.X+x, bounds.Min.Y+y).RGBA()
			if gray < 205*257 {
				columns[x]++
				rows[y]++
				total++
			}
		}
	}
	if total < 100 {
		return bounds
	}
	// Ignore isolated dust marks near the borders of a scanned page.
	inkRange := func(counts []int) (int, int) {
		low, high := 0, len(counts)
		threshold := max(1, total/300)
		for sum := 0; low < high && sum+counts[low] < threshold; low++ {
			sum += counts[low]
		}
		for sum := 0; high > low && sum+counts[high-1] < threshold; high-- {
			sum += counts[high-1]
		}
		return low, high
	}
	left, right := inkRange(columns)
	top, bottom := inkRange(rows)
	return image.Rect(left, top, right, bottom).Add(bounds.Min).Inset(-max(8, bounds.Dx()/80)).Intersect(bounds)
}

func receiptComplete(fields gin.H) bool {
	return fields["date"] != "" && fields["fillingStation"] != "" && fields["fuelSubType"] != "" &&
		fields["fuelQuantity"] != nil && fields["perUnitPrice"] != nil && fields["totalAmount"] != nil &&
		fields["amountEstimated"] == false
}

func scanReceiptPDF(ctx context.Context, input, dir string) (gin.H, string) {
	text, err := exec.CommandContext(ctx, "pdftotext", "-f", "1", "-l", "1", "-layout", input, "-").Output()
	if err != nil {
		return nil, "PDF konnte nicht gelesen werden. Bitte eine ungeschützte PDF-Datei auswählen."
	}
	if fields := parseReceipt(string(text)); receiptComplete(fields) {
		return fields, ""
	}
	page := filepath.Join(dir, "page")
	if err = exec.CommandContext(ctx, "pdftoppm", "-f", "1", "-l", "1", "-singlefile", "-scale-to", "3000", "-gray", "-png", input, page).Run(); err != nil {
		return nil, "Die erste Seite des PDFs konnte nicht gelesen werden."
	}
	return scanReceiptImage(ctx, page+".png", dir, string(text))
}

func scanReceiptImage(ctx context.Context, input, dir string, readings ...string) (gin.H, string) {
	preview := filepath.Join(dir, "preview.png")
	prepare := exec.CommandContext(ctx, "convert", "-limit", "thread", "2", input, "-auto-orient",
		"-background", "white", "-alpha", "remove", "-alpha", "off", "-colorspace", "Gray",
		"-resize", "3000x3000>", "-depth", "8", "png:"+preview)
	if err := prepare.Run(); err != nil {
		return nil, "Bildaufbereitung fehlgeschlagen"
	}
	file, err := os.Open(preview)
	if err != nil {
		return nil, "Bildaufbereitung fehlgeschlagen"
	}
	img, err := png.Decode(file)
	file.Close()
	if err != nil {
		return nil, "Bildaufbereitung fehlgeschlagen"
	}

	type ocrPass struct {
		path     string
		crop     image.Rectangle
		size     string
		psm      string
		language string
		contrast []string
	}
	bounds := img.Bounds()
	location := locateReceiptPaper(img)
	paper := location.bounds
	size := "1600x2400"
	stretch := []string{"-contrast-stretch", "0.5%x1%", "-sharpen", "0x1"}
	if paper == bounds {
		paper = receiptInkBounds(img)
	}
	if paper != bounds {
		size = "1000x2400"
	}
	normal := []string{"-auto-level", "-sharpen", "0x1"}
	local := []string{"-lat", "41x41-2%"}
	passes := []ocrPass{
		{preview, paper, size, "6", "deu+eng", normal},
	}
	if paper != location.bounds {
		passes = append(passes, ocrPass{preview, paper, size, "6", "deu+eng", stretch})
	}
	aligned := filepath.Join(dir, "aligned.png")
	if crop := alignReceiptPaper(ctx, preview, aligned, location); !crop.Empty() {
		header := crop
		header.Max.Y = crop.Dy() / 3
		product := header
		product.Min.Y = crop.Dy() / 20
		passes = append(passes,
			ocrPass{aligned, crop, "1000x2400", "6", "deu+eng", stretch},
			ocrPass{aligned, product, "1300x1600", "4", "deu", stretch},
			ocrPass{aligned, header, "1300x1600", "6", "eng", stretch},
		)
	}
	passes = append(passes, ocrPass{preview, paper, size, "11", "deu+eng", local})
	if paper != bounds {
		if location.bounds != bounds {
			passes = append(passes,
				ocrPass{preview, paper, size, "11", "deu+eng", []string{"-lat", "41x41-2.5%"}},
				ocrPass{preview, paper.Inset(max(2, paper.Dx()/100)), size, "11", "deu+eng", local},
			)
		}
		// The fuel line is usually near the top. Scan it as a block at higher resolution.
		header := paper
		header.Max.Y = header.Min.Y + header.Dy()*2/5
		passes = append(passes,
			ocrPass{preview, header, "1200x2000", "6", "deu+eng", []string{"-lat", "41x41-3%"}},
			ocrPass{preview, bounds, "1600x2400", "11", "deu+eng", normal},
		)
	}

	processed := filepath.Join(dir, "ocr.png")
	var fields gin.H
	if len(readings) > 0 {
		fields = parseReceipt(readings...)
	}
	for _, pass := range passes {
		if ctx.Err() != nil {
			break
		}
		crop := fmt.Sprintf("%dx%d+%d+%d", pass.crop.Dx(), pass.crop.Dy(), pass.crop.Min.X, pass.crop.Min.Y)
		args := []string{"-limit", "thread", "2", pass.path, "-crop", crop, "+repage", "-resize", pass.size}
		args = append(args, pass.contrast...)
		args = append(args, "-bordercolor", "white", "-border", "12", processed)
		if err := exec.CommandContext(ctx, "convert", args...).Run(); err != nil {
			continue
		}
		ocr := exec.CommandContext(ctx, "tesseract", processed, "stdout", "-l", pass.language, "--psm", pass.psm)
		ocr.Env = append(os.Environ(), "OMP_THREAD_LIMIT=2")
		text, err := ocr.Output()
		if err != nil {
			continue
		}
		readings = append(readings, string(text))
		fields = parseReceipt(readings...)
		if receiptComplete(fields) {
			break
		}
	}
	if fields == nil {
		return nil, "Texterkennung fehlgeschlagen. Bitte manuell eintragen."
	}
	return fields, ""
}
