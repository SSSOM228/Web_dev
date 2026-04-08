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
	Shr_Kv float64
	Shr_Ne float64
	Shr_Kp float64
	Shr_Pp float64
	Shr_Qp float64
	Shr_Sp float64
	Shr_Ip float64

	Total_Kv float64
	Total_Ne float64
	Total_Kp float64
	Total_Pp float64
	Total_Qp float64
	Total_Sp float64
	Total_Ip float64
}

type Equipment struct {
	Count int
	Pn    float64
	Kv    float64
	TgFi  float64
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
	funcMap := template.FuncMap{"abs": math.Abs}
	tmpl := template.Must(template.New("index.html").Funcs(funcMap).ParseFiles("templates/index.html"))

	data := PageData{}

	if r.Method == http.MethodPost {
		pn_grinder, _ := strconv.ParseFloat(r.FormValue("pn_grinder"), 64)
		kv_polisher, _ := strconv.ParseFloat(r.FormValue("kv_polisher"), 64)
		tg_saw, _ := strconv.ParseFloat(r.FormValue("tg_saw"), 64)

		u_n := 0.38

		shrEq := []Equipment{
			{Count: 4, Pn: pn_grinder, Kv: 0.15, TgFi: 1.33},
			{Count: 2, Pn: 14, Kv: 0.12, TgFi: 1},
			{Count: 4, Pn: 42, Kv: 0.15, TgFi: 1.33},
			{Count: 1, Pn: 36, Kv: 0.3, TgFi: tg_saw},
			{Count: 1, Pn: 20, Kv: 0.5, TgFi: 0.75},
			{Count: 1, Pn: 40, Kv: kv_polisher, TgFi: 1},
			{Count: 2, Pn: 32, Kv: 0.2, TgFi: 1},
			{Count: 1, Pn: 20, Kv: 0.65, TgFi: 0.75},
		}

		var shrSum_nPn, shrSum_nPnKv, shrSum_nPnKvTg, shrSum_nPn2 float64

		for _, eq := range shrEq {
			nPn := float64(eq.Count) * eq.Pn
			shrSum_nPn += nPn
			shrSum_nPnKv += nPn * eq.Kv
			shrSum_nPnKvTg += nPn * eq.Kv * eq.TgFi
			shrSum_nPn2 += float64(eq.Count) * (eq.Pn * eq.Pn)
		}

		shr_Kv := shrSum_nPnKv / shrSum_nPn
		shr_Ne := (shrSum_nPn * shrSum_nPn) / shrSum_nPn2

		shr_Kp := 1.25

		shr_Pp := shr_Kp * shrSum_nPnKv
		shr_Qp := 1.0 * shrSum_nPnKvTg
		shr_Sp := math.Sqrt(shr_Pp*shr_Pp + shr_Qp*shr_Qp)
		shr_Ip := shr_Pp / u_n

		tpEq := []Equipment{
			{Count: 2, Pn: 100, Kv: 0.2, TgFi: 3},
			{Count: 2, Pn: 120, Kv: 0.8, TgFi: 0},
		}

		var totalSum_nPn, totalSum_nPnKv, totalSum_nPnKvTg, totalSum_nPn2 float64

		totalSum_nPn += 3 * shrSum_nPn
		totalSum_nPnKv += 3 * shrSum_nPnKv
		totalSum_nPnKvTg += 3 * shrSum_nPnKvTg
		totalSum_nPn2 += 3 * shrSum_nPn2

		for _, eq := range tpEq {
			nPn := float64(eq.Count) * eq.Pn
			totalSum_nPn += nPn
			totalSum_nPnKv += nPn * eq.Kv
			totalSum_nPnKvTg += nPn * eq.Kv * eq.TgFi
			totalSum_nPn2 += float64(eq.Count) * (eq.Pn * eq.Pn)
		}

		total_Kv := totalSum_nPnKv / totalSum_nPn
		total_Ne := (totalSum_nPn * totalSum_nPn) / totalSum_nPn2

		total_Kp := 0.7

		total_Pp := total_Kp * totalSum_nPnKv
		total_Qp := total_Kp * totalSum_nPnKvTg
		total_Sp := math.Sqrt(total_Pp*total_Pp + total_Qp*total_Qp)
		total_Ip := total_Pp / u_n

		data.Result = &CalculationResult{
			Shr_Kv: shr_Kv, Shr_Ne: shr_Ne, Shr_Kp: shr_Kp,
			Shr_Pp: shr_Pp, Shr_Qp: shr_Qp, Shr_Sp: shr_Sp, Shr_Ip: shr_Ip,
			Total_Kv: total_Kv, Total_Ne: total_Ne, Total_Kp: total_Kp,
			Total_Pp: total_Pp, Total_Qp: total_Qp, Total_Sp: total_Sp, Total_Ip: total_Ip,
		}
	}

	tmpl.Execute(w, data)
}
