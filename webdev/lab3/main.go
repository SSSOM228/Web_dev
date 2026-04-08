package main

import (
	"html/template"
	"log"
	"math"
	"net/http"
	"strconv"
)

type PageData struct {
	Result *CalculationResult
}

type CalculationResult struct {
	DeltaW1    float64
	W1         float64
	Profit1    float64
	W2         float64
	Penalty1   float64
	NetProfit1 float64

	DeltaW2    float64
	W3         float64
	Profit2    float64
	W4         float64
	Penalty2   float64
	NetProfit2 float64
}

func normalCDF(x, mu, sigma float64) float64 {
	return 0.5 * (1 + math.Erf((x-mu)/(sigma*math.Sqrt2)))
}

func main() {
	fs := http.FileServer(http.Dir("styles"))
	http.Handle("/styles/", http.StripPrefix("/styles/", fs))

	http.HandleFunc("/", handler)

	log.Println("Сервер запущено на http://localhost:8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal("Помилка запуску сервера: ", err)
	}
}

func handler(w http.ResponseWriter, r *http.Request) {
	funcMap := template.FuncMap{
		"abs": math.Abs,
	}
	tmpl := template.Must(template.New("index.html").Funcs(funcMap).ParseFiles("templates/index.html"))
	data := PageData{}

	if r.Method == http.MethodPost {
		Pc, _ := strconv.ParseFloat(r.FormValue("Pc"), 64)
		sigma1, _ := strconv.ParseFloat(r.FormValue("sigma1"), 64)
		sigma2, _ := strconv.ParseFloat(r.FormValue("sigma2"), 64)
		B, _ := strconv.ParseFloat(r.FormValue("B"), 64)

		lowerBound := Pc - (Pc * 0.05)
		upperBound := Pc + (Pc * 0.05)

		deltaW1 := math.Round((normalCDF(upperBound, Pc, sigma1)-normalCDF(lowerBound, Pc, sigma1))*100) / 100

		W1 := Pc * 24 * deltaW1
		Profit1 := W1 * B

		W2 := Pc * 24 * (1 - deltaW1)
		Penalty1 := W2 * B

		deltaW2 := math.Round((normalCDF(upperBound, Pc, sigma2)-normalCDF(lowerBound, Pc, sigma2))*100) / 100

		W3 := Pc * 24 * deltaW2
		Profit2 := W3 * B

		W4 := Pc * 24 * (1 - deltaW2)
		Penalty2 := W4 * B

		data.Result = &CalculationResult{
			DeltaW1:    deltaW1 * 100,
			W1:         W1,
			Profit1:    Profit1,
			W2:         W2,
			Penalty1:   Penalty1,
			NetProfit1: Profit1 - Penalty1,

			DeltaW2:    deltaW2 * 100,
			W3:         W3,
			Profit2:    Profit2,
			W4:         W4,
			Penalty2:   Penalty2,
			NetProfit2: Profit2 - Penalty2,
		}
	}

	tmpl.Execute(w, data)
}
