package controllers

import (
	"context"
	"fmt"
	"image"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

func receiptPaperBounds(img image.Image) image.Rectangle {
	bounds := img.Bounds()
	step := max(1, (max(bounds.Dx(), bounds.Dy())+179)/180)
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
	var best image.Rectangle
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
		for i := 0; i < len(queue); i++ {
			point := queue[i]
			component = component.Union(image.Rectangle{Min: point, Max: point.Add(image.Pt(1, 1))})
			for _, offset := range neighbors {
				next := point.Add(offset)
				if next.In(grid) && paper.GrayAt(next.X, next.Y).Y != 0 {
					paper.Pix[next.Y*paper.Stride+next.X] = 0
					queue = append(queue, next)
				}
			}
		}
		if len(queue) > bestSize && len(queue)*2 >= component.Dx()*component.Dy() {
			best, bestSize = component, len(queue)
		}
	}
	gridArea := grid.Dx() * grid.Dy()
	if bestSize < gridArea/12 || best.Dx()*best.Dy() >= gridArea*9/10 {
		return bounds
	}
	crop := image.Rectangle{
		Min: best.Min.Mul(step).Add(bounds.Min),
		Max: best.Max.Mul(step).Add(bounds.Min),
	}
	return crop.Inset(-step * 2).Intersect(bounds)
}

func scanReceiptImage(ctx context.Context, input, dir string) (gin.H, string) {
	preview := filepath.Join(dir, "preview.png")
	prepare := exec.CommandContext(ctx, "convert", "-limit", "thread", "2", input, "-auto-orient",
		"-background", "white", "-alpha", "remove", "-alpha", "off", "-colorspace", "Gray",
		"-resize", "2200x2200>", "-depth", "8", "png:"+preview)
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
		crop     image.Rectangle
		size     string
		psm      string
		contrast []string
	}
	bounds := img.Bounds()
	paper := receiptPaperBounds(img)
	size := "1600x2400"
	if paper != bounds {
		size = "1000x2400"
	}
	normal := []string{"-auto-level", "-sharpen", "0x1"}
	local := []string{"-lat", "41x41-2%"}
	passes := []ocrPass{
		{paper, size, "6", normal},
		{paper, size, "11", local},
	}
	if paper != bounds {
		// The fuel line is usually near the top. Scan it as a block at higher resolution.
		header := paper
		header.Max.Y = header.Min.Y + header.Dy()*2/5
		passes = append(passes,
			ocrPass{header, "1200x2000", "6", []string{"-lat", "41x41-3%"}},
			ocrPass{bounds, "1600x2400", "11", normal},
		)
	}

	processed := filepath.Join(dir, "ocr.png")
	var readings []string
	var fields gin.H
	for _, pass := range passes {
		if ctx.Err() != nil {
			break
		}
		crop := fmt.Sprintf("%dx%d+%d+%d", pass.crop.Dx(), pass.crop.Dy(), pass.crop.Min.X, pass.crop.Min.Y)
		args := []string{"-limit", "thread", "2", preview, "-crop", crop, "+repage", "-resize", pass.size}
		args = append(args, pass.contrast...)
		args = append(args, "-bordercolor", "white", "-border", "12", processed)
		if err := exec.CommandContext(ctx, "convert", args...).Run(); err != nil {
			continue
		}
		ocr := exec.CommandContext(ctx, "tesseract", processed, "stdout", "-l", "deu+eng", "--psm", pass.psm)
		ocr.Env = append(os.Environ(), "OMP_THREAD_LIMIT=2")
		text, err := ocr.Output()
		if err != nil {
			continue
		}
		readings = append(readings, string(text))
		fields = parseReceipt(readings...)
		if fields["date"] != "" && fields["fillingStation"] != "" && fields["fuelSubType"] != "" &&
			fields["fuelQuantity"] != nil && fields["perUnitPrice"] != nil && fields["amountEstimated"] == false {
			break
		}
	}
	if fields == nil {
		return nil, "Texterkennung fehlgeschlagen. Bitte manuell eintragen."
	}
	return fields, ""
}
