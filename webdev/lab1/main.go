package main

import (
	"html/template"
	"log"
	"net/http"
	"strconv"
)

type PageData struct {
	Task1Result *Task1Result
	Task2Result *Task2Result
}

type Task1Result struct {
	K_RS, K_RG             float64
	HC, CC, SC, NC, OC, AC float64
	HG, CG, SG, NG, OG     float64
	Q_HP, Q_HS, Q_HG       float64
}

type Task2Result struct {
	CP, HP, OP, SP, AP, VP float64
	Q_P                    float64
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
		task := r.FormValue("task")
		if task == "1" {
			H, _ := strconv.ParseFloat(r.FormValue("H"), 64)
			C, _ := strconv.ParseFloat(r.FormValue("C"), 64)
			S, _ := strconv.ParseFloat(r.FormValue("S"), 64)
			N, _ := strconv.ParseFloat(r.FormValue("N"), 64)
			O, _ := strconv.ParseFloat(r.FormValue("O"), 64)
			W, _ := strconv.ParseFloat(r.FormValue("W"), 64)
			A, _ := strconv.ParseFloat(r.FormValue("A"), 64)

			k_rs := 100 / (100 - W)
			k_rg := 100 / (100 - W - A)

			q_hp := (339*C + 1030*H - 108.8*(O-S) - 25*W) / 1000

			data.Task1Result = &Task1Result{
				K_RS: k_rs,
				K_RG: k_rg,
				HC:   H * k_rs, CC: C * k_rs, SC: S * k_rs, NC: N * k_rs, OC: O * k_rs, AC: A * k_rs,
				HG: H * k_rg, CG: C * k_rg, SG: S * k_rg, NG: N * k_rg, OG: O * k_rg,
				Q_HP: q_hp,
				Q_HS: (q_hp + 0.025*W) * 100 / (100 - W),
				Q_HG: (q_hp + 0.025*W) * 100 / (100 - W - A),
			}
		} else if task == "2" {
			C_g, _ := strconv.ParseFloat(r.FormValue("C_g"), 64)
			H_g, _ := strconv.ParseFloat(r.FormValue("H_g"), 64)
			O_g, _ := strconv.ParseFloat(r.FormValue("O_g"), 64)
			S_g, _ := strconv.ParseFloat(r.FormValue("S_g"), 64)
			V_g, _ := strconv.ParseFloat(r.FormValue("V_g"), 64)
			W_r, _ := strconv.ParseFloat(r.FormValue("W_r"), 64)
			A_d, _ := strconv.ParseFloat(r.FormValue("A_d"), 64)
			Q_daf, _ := strconv.ParseFloat(r.FormValue("Q_daf"), 64)

			A_p := A_d * (100 - W_r) / 100
			k_mass := (100 - W_r - A_p) / 100

			data.Task2Result = &Task2Result{
				CP:  C_g * k_mass,
				HP:  H_g * k_mass,
				OP:  O_g * k_mass,
				SP:  S_g * k_mass,
				AP:  A_p,
				VP:  V_g * (100 - W_r) / 100,
				Q_P: Q_daf*k_mass - 0.025*W_r,
			}
		}
	}

	tmpl.Execute(w, data)
}
