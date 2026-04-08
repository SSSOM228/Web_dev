package main

import (
	"html/template"
	"log"
	"math"
	"net/http"
	"strconv"
)

type PageData struct {
	Task1 *ResultTask1
	Task2 *ResultTask2
	Task3 *ResultTask3
}

type ResultTask1 struct {
	Im   float64
	ImPa float64
	Sek  float64
	Smin float64
}

type ResultTask2 struct {
	Xc   float64
	Xt   float64
	Xsum float64
	Ip0  float64
}

type ResultTask3 struct {
	Rsh_n       float64
	Xsh_n       float64
	Zsh_n       float64
	Rsh_n_min   float64
	Xsh_n_min   float64
	Zsh_n_min   float64
	Ish_n_3     float64
	Ish_n_2     float64
	Ish_n_min_3 float64
	Ish_n_min_2 float64

	Rl       float64
	Xl       float64
	Rsum_n   float64
	Xsum_n   float64
	Zsum_n   float64
	Rsum_min float64
	Xsum_min float64
	Zsum_min float64
	Il_n_3   float64
	Il_n_2   float64
	Il_min_3 float64
	Il_min_2 float64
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
		sqrt3 := 1.73
		task := r.FormValue("task")

		if task == "1" {
			Ik, _ := strconv.ParseFloat(r.FormValue("t1_Ik"), 64)
			t_f, _ := strconv.ParseFloat(r.FormValue("t1_tf"), 64)
			Sm, _ := strconv.ParseFloat(r.FormValue("t1_Sm"), 64)
			Unom, _ := strconv.ParseFloat(r.FormValue("t1_Unom"), 64)
			Jek, _ := strconv.ParseFloat(r.FormValue("t1_Jek"), 64)
			Ct, _ := strconv.ParseFloat(r.FormValue("t1_Ct"), 64)

			Im := (Sm / 2) / (sqrt3 * Unom)
			ImPa := 2 * Im
			Sek := Im / Jek
			Smin := (Ik * math.Sqrt(t_f)) / Ct

			data.Task1 = &ResultTask1{Im: Im, ImPa: ImPa, Sek: Sek, Smin: Smin}

		} else if task == "2" {
			Ucn, _ := strconv.ParseFloat(r.FormValue("t2_Ucn"), 64)
			Sk, _ := strconv.ParseFloat(r.FormValue("t2_Sk"), 64)
			Snom_t, _ := strconv.ParseFloat(r.FormValue("t2_Snom_t"), 64)
			Uk, _ := strconv.ParseFloat(r.FormValue("t2_Uk"), 64)

			Xc := (Ucn * Ucn) / Sk
			Xt := (Uk / 100) * ((Ucn * Ucn) / Snom_t)
			Xsum := Xc + Xt
			Ip0 := Ucn / (sqrt3 * Xsum)

			data.Task2 = &ResultTask2{Xc: Xc, Xt: Xt, Xsum: Xsum, Ip0: Ip0}

		} else if task == "3" {
			Uvn, _ := strconv.ParseFloat(r.FormValue("t3_Uvn"), 64)
			Unn, _ := strconv.ParseFloat(r.FormValue("t3_Unn"), 64)
			Snom_t3, _ := strconv.ParseFloat(r.FormValue("t3_Snom_t"), 64)
			Uk_max, _ := strconv.ParseFloat(r.FormValue("t3_Uk_max"), 64)
			Rcn, _ := strconv.ParseFloat(r.FormValue("t3_Rcn"), 64)
			Xcn, _ := strconv.ParseFloat(r.FormValue("t3_Xcn"), 64)
			Rcmin, _ := strconv.ParseFloat(r.FormValue("t3_Rcmin"), 64)
			Xcmin, _ := strconv.ParseFloat(r.FormValue("t3_Xcmin"), 64)

			L_line, _ := strconv.ParseFloat(r.FormValue("t3_L"), 64)
			R0, _ := strconv.ParseFloat(r.FormValue("t3_R0"), 64)
			X0, _ := strconv.ParseFloat(r.FormValue("t3_X0"), 64)

			Xt3 := (Uk_max * Uvn * Uvn) / (100 * Snom_t3)

			Xsh := Xcn + Xt3
			// Zsh := math.Sqrt(Rcn*Rcn + Xsh*Xsh)
			Xsh_min := Xcmin + Xt3
			// Zsh_min := math.Sqrt(Rcmin*Rcmin + Xsh_min*Xsh_min)

			Kpr := (Unn * Unn) / (Uvn * Uvn)

			Rsh_n := Rcn * Kpr
			Xsh_n := Xsh * Kpr
			Zsh_n := math.Sqrt(Rsh_n*Rsh_n + Xsh_n*Xsh_n)

			Rsh_n_min := Rcmin * Kpr
			Xsh_n_min := Xsh_min * Kpr
			Zsh_n_min := math.Sqrt(Rsh_n_min*Rsh_n_min + Xsh_n_min*Xsh_n_min)

			Ish_n_3 := (Unn * 1000) / (sqrt3 * Zsh_n)
			Ish_n_2 := Ish_n_3 * (sqrt3 / 2)
			Ish_n_min_3 := (Unn * 1000) / (sqrt3 * Zsh_n_min)
			Ish_n_min_2 := Ish_n_min_3 * (sqrt3 / 2)

			Rl := L_line * R0
			Xl := L_line * X0

			Rsum_n := Rl + Rsh_n
			Xsum_n := Xl + Xsh_n
			Zsum_n := math.Sqrt(Rsum_n*Rsum_n + Xsum_n*Xsum_n)

			Rsum_min := Rl + Rsh_n_min
			Xsum_min := Xl + Xsh_n_min
			Zsum_min := math.Sqrt(Rsum_min*Rsum_min + Xsum_min*Xsum_min)

			Il_n_3 := (Unn * 1000) / (sqrt3 * Zsum_n)
			Il_n_2 := Il_n_3 * (sqrt3 / 2)
			Il_min_3 := (Unn * 1000) / (sqrt3 * Zsum_min)
			Il_min_2 := Il_min_3 * (sqrt3 / 2)

			data.Task3 = &ResultTask3{
				Rsh_n: Rsh_n, Xsh_n: Xsh_n, Zsh_n: Zsh_n,
				Rsh_n_min: Rsh_n_min, Xsh_n_min: Xsh_n_min, Zsh_n_min: Zsh_n_min,
				Ish_n_3: Ish_n_3, Ish_n_2: Ish_n_2,
				Ish_n_min_3: Ish_n_min_3, Ish_n_min_2: Ish_n_min_2,
				Rl: Rl, Xl: Xl,
				Rsum_n: Rsum_n, Xsum_n: Xsum_n, Zsum_n: Zsum_n,
				Rsum_min: Rsum_min, Xsum_min: Xsum_min, Zsum_min: Zsum_min,
				Il_n_3: Il_n_3, Il_n_2: Il_n_2,
				Il_min_3: Il_min_3, Il_min_2: Il_min_2,
			}
		}
	}

	tmpl.Execute(w, data)
}
