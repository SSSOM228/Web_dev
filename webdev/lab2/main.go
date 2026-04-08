package main

import (
	"html/template"
	"log"
	"net/http"
	"strconv"
)

type PageData struct {
	Result *ResultTask1
}

type ResultTask1 struct {
	K_Coal float64
	E_Coal float64

	K_Mazut float64
	E_Mazut float64

	K_Gas float64
	E_Gas float64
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
	tmpl := template.Must(template.ParseFiles("templates/index.html"))
	data := PageData{}

	if r.Method == http.MethodPost {
		qCoal, _ := strconv.ParseFloat(r.FormValue("q_coal"), 64)
		aCoal, _ := strconv.ParseFloat(r.FormValue("a_coal"), 64)
		arCoal, _ := strconv.ParseFloat(r.FormValue("ar_coal"), 64)
		gCoal, _ := strconv.ParseFloat(r.FormValue("g_coal"), 64)
		nCoal, _ := strconv.ParseFloat(r.FormValue("n_coal"), 64)
		bCoal, _ := strconv.ParseFloat(r.FormValue("b_coal"), 64)

		qMazut, _ := strconv.ParseFloat(r.FormValue("q_mazut"), 64)
		aMazut, _ := strconv.ParseFloat(r.FormValue("a_mazut"), 64)
		arMazut, _ := strconv.ParseFloat(r.FormValue("ar_mazut"), 64)
		gMazut, _ := strconv.ParseFloat(r.FormValue("g_mazut"), 64)
		nMazut, _ := strconv.ParseFloat(r.FormValue("n_mazut"), 64)
		bMazut, _ := strconv.ParseFloat(r.FormValue("b_mazut"), 64)

		kCoal := (1000000 / qCoal) * aCoal * (arCoal / (100 - gCoal)) * (1 - nCoal)
		eCoal := 0.000001 * kCoal * qCoal * bCoal

		kMazut := (1000000 / qMazut) * aMazut * (arMazut / (100 - gMazut)) * (1 - nMazut)
		eMazut := 0.000001 * kMazut * qMazut * bMazut

		kGas := 0.0
		eGas := 0.0

		data.Result = &ResultTask1{
			K_Coal:  kCoal,
			E_Coal:  eCoal,
			K_Mazut: kMazut,
			E_Mazut: eMazut,
			K_Gas:   kGas,
			E_Gas:   eGas,
		}
	}

	tmpl.Execute(w, data)
}
