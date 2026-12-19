package graphic_plotter

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/xuri/excelize/v2"

	"main/configs"
)

func TestPlotWritesHTMLFromExcel(t *testing.T) {
	dir := t.TempDir()
	xlsxPath := filepath.Join(dir, "result_test.xlsx")
	htmlPath := filepath.Join(dir, "result_test.html")

	f := excelize.NewFile()
	defer f.Close()
	_ = f.SetCellValue("Sheet1", "A1", "Simulation time")
	_ = f.SetCellValue("Sheet1", "B1", "Surface coverage")
	_ = f.SetCellValue("Sheet1", "A2", 0.0)
	_ = f.SetCellValue("Sheet1", "B2", 0.0)
	_ = f.SetCellValue("Sheet1", "A3", 1e-7)
	_ = f.SetCellValue("Sheet1", "B3", 0.05)
	if err := f.SaveAs(xlsxPath); err != nil {
		t.Fatal(err)
	}

	p := New(xlsxPath, htmlPath, "T300K", []configs.GraphicToPlot{
		{XAxis: "Simulation time", YAxis: "Surface coverage"},
	})
	if err := p.Plot(); err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(htmlPath)
	if err != nil || st.Size() < 100 {
		t.Fatalf("expected non-trivial html, err=%v", err)
	}
}