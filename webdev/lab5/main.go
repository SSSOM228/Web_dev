package main

import (
	"html/template"
	"log"
	"net/http"
	"strconv"
)

type PageData struct {
	Task1 *ResultTask1
	Task2 *ResultTask2
}

type ResultTask1 struct {
	W_oc     float64
	Tb_oc    float64
	Ka_oc104 float64
	Kp_oc104 float64
	W_dk104  float64
	W_dc     float64
}

type ResultTask2 struct {
	Mw_a float64
	Mw_p float64
	Mz   float64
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
			w_sw110, _ := strconv.ParseFloat(r.FormValue("w_sw110"), 64)
			t_sw110, _ := strconv.ParseFloat(r.FormValue("t_sw110"), 64)

			w_l110, _ := strconv.ParseFloat(r.FormValue("w_l110"), 64)
			t_l110, _ := strconv.ParseFloat(r.FormValue("t_l110"), 64)

			w_t110, _ := strconv.ParseFloat(r.FormValue("w_t110"), 64)
			t_t110, _ := strconv.ParseFloat(r.FormValue("t_t110"), 64)

			w_sw10, _ := strconv.ParseFloat(r.FormValue("w_sw10"), 64)
			t_sw10, _ := strconv.ParseFloat(r.FormValue("t_sw10"), 64)

			w_c10, _ := strconv.ParseFloat(r.FormValue("w_c10"), 64)
			t_c10, _ := strconv.ParseFloat(r.FormValue("t_c10"), 64)
			n_c10, _ := strconv.ParseFloat(r.FormValue("n_c10"), 64)

			kp_max, _ := strconv.ParseFloat(r.FormValue("kp_max"), 64)
			w_cb, _ := strconv.ParseFloat(r.FormValue("w_cb"), 64)

			w_oc := w_sw110 + w_l110 + w_t110 + w_sw10 + (w_c10 * n_c10)

			t_b_oc := (w_sw110*t_sw110 + w_l110*t_l110 + w_t110*t_t110 + w_sw10*t_sw10 + (w_c10*n_c10)*t_c10) / w_oc

			ka_oc := (w_oc * t_b_oc) / 8760
			kp_oc := 1.2 * kp_max / 8760

			w_dk := 2 * w_oc * (ka_oc + kp_oc)
			w_dc := w_dk + w_cb

			data.Task1 = &ResultTask1{
				W_oc:     w_oc,
				Tb_oc:    t_b_oc,
				Ka_oc104: ka_oc * 10000,
				Kp_oc104: kp_oc * 10000,
				W_dk104:  w_dk * 10000,
				W_dc:     w_dc,
			}

		} else if task == "2" {
			za, _ := strconv.ParseFloat(r.FormValue("z_a"), 64)
			zp, _ := strconv.ParseFloat(r.FormValue("z_p"), 64)
			w, _ := strconv.ParseFloat(r.FormValue("w"), 64)
			tb_years, _ := strconv.ParseFloat(r.FormValue("t_b_years"), 64)
			kp_years, _ := strconv.ParseFloat(r.FormValue("k_p_years"), 64)
			pm, _ := strconv.ParseFloat(r.FormValue("p_m"), 64)
			tm, _ := strconv.ParseFloat(r.FormValue("t_m"), 64)

			mw_a := w * tb_years * pm * tm
			mw_p := kp_years * pm * tm
			mz := za*mw_a + zp*mw_p

			data.Task2 = &ResultTask2{
				Mw_a: mw_a,
				Mw_p: mw_p,
				Mz:   mz,
			}
		}
	}

	tmpl.Execute(w, data)
}
