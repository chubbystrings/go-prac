package prices

import (
	"fmt"

	"example.com/price-calculator/conversion"
	"example.com/price-calculator/iomanager"
)

type TaxIncludedPriceJob struct {
	ioManager         iomanager.IoManager `json:"-"`
	TaxRate           float64                 `json:"tax_rate"`
	InputPrices       []float64               `json:"input_prices"`
	TaxIncludedPrices map[string]string       `json:"tax_included_prices"`
}

func (job *TaxIncludedPriceJob) LoadData() {
	lines, err := job.ioManager.ReadLines()

	if err != nil {
		fmt.Println("an error occurred while scanning file")
		fmt.Println(err)
		return
	}

	prices, err := conversion.StringsToFloats(lines)

	if err != nil {
		fmt.Println("conversion failed")
		fmt.Println(err)
	}

	job.InputPrices = prices
}

func (job *TaxIncludedPriceJob) Progress() {
	job.LoadData()
	result := make(map[string]string)
	for _, price := range job.InputPrices {
		taxRatePrices := (1 + job.TaxRate) * price
		result[fmt.Sprintf("%.2f", price)] = fmt.Sprintf("%.2f", taxRatePrices)
	}

	job.TaxIncludedPrices = result
	job.ioManager.WriteResult(job)
}

func NewTaxIncludedPriceJob(io iomanager.IoManager, taxRate float64) *TaxIncludedPriceJob {
	return &TaxIncludedPriceJob{
		ioManager:   io,
		InputPrices: []float64{10, 20, 30},
		TaxRate:     taxRate,
	}
}
