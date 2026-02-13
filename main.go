package main

import (
	"encoding/json"
	"math"
	"net/http"
	"strconv"
	"text/template"
)

// prac_6_integral — підінтегральна функція (нормований гаус)
func prac6Integral(p, sigma, Pc float64) float64 {
	if sigma == 0 {
		return 0
	}
	coef := 1 / (sigma * math.Sqrt(2*math.Pi))
	return coef * math.Exp(-((p-Pc)*(p-Pc))/(2*sigma*sigma))
}

// integrateSimpson обчислює інтеграл f на [a, b] методом Сімпсона
func integrateSimpson(a, b float64, n int, sigma, Pc float64) float64 {
	if n&1 != 0 {
		n++
	}
	h := (b - a) / float64(n)
	sum := prac6Integral(a, sigma, Pc) + prac6Integral(b, sigma, Pc)
	for i := 1; i < n; i++ {
		x := a + float64(i)*h
		if i&1 == 1 {
			sum += 4 * prac6Integral(x, sigma, Pc)
		} else {
			sum += 2 * prac6Integral(x, sigma, Pc)
		}
	}
	return sum * h / 3
}

type calcInput struct {
	Pc     float64
	Sigma1 float64
	Sigma2 float64
	B      float64
}

type calcResponse struct {
	Res1   float64 `json:"res1"`
	Res2   float64 `json:"res2"`
	Sigma1 float64 `json:"sigma1"`
	Sigma2 float64 `json:"sigma2"`
}

type errorResponse struct {
	Errors string `json:"errors"`
}

func formValue(r *http.Request, name string) string {
	if r.MultipartForm != nil && r.MultipartForm.Value != nil {
		if v := r.MultipartForm.Value[name]; len(v) > 0 {
			return v[0]
		}
	}
	return r.FormValue(name)
}

func parseForm(r *http.Request) (calcInput, bool) {
	var in calcInput
	pcStr := formValue(r, "Pc")
	s1Str := formValue(r, "sigma1")
	s2Str := formValue(r, "sigma2")
	bStr := formValue(r, "B")
	if pcStr == "" || s1Str == "" || s2Str == "" || bStr == "" {
		return in, false
	}
	pc, e1 := strconv.ParseFloat(pcStr, 64)
	s1, e2 := strconv.ParseFloat(s1Str, 64)
	s2, e3 := strconv.ParseFloat(s2Str, 64)
	b, e4 := strconv.ParseFloat(bStr, 64)
	if e1 != nil || e2 != nil || e3 != nil || e4 != nil {
		return in, false
	}
	in.Pc = pc
	in.Sigma1 = s1
	in.Sigma2 = s2
	in.B = b
	return in, true
}

func calculate(in calcInput) calcResponse {
	low := in.Pc - 0.05*in.Pc
	high := in.Pc + 0.05*in.Pc
	const n = 200
	qW1 := integrateSimpson(low, high, n, in.Sigma1, in.Pc)
	W1 := in.Pc * 24 * qW1
	P1 := W1 * in.B
	W2 := in.Pc * 24 * (1 - qW1)
	SH1 := W2 * in.B
	res1 := P1 - SH1

	qW2 := integrateSimpson(low, high, n, in.Sigma2, in.Pc)
	W3 := in.Pc * 24 * qW2
	P2 := W3 * in.B
	W4 := in.Pc * 24 * (1 - qW2)
	SH2 := W4 * in.B
	res2 := P2 - SH2

	return calcResponse{
		Res1:   math.Round(res1*100) / 100,
		Res2:   math.Round(res2*100) / 100,
		Sigma1: in.Sigma1,
		Sigma2: in.Sigma2,
	}
}

func handleSubmit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	// FormData у fetch відправляється як multipart/form-data
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		if err == http.ErrNotMultipart {
			_ = r.ParseForm()
		} else {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(errorResponse{Errors: "invalid form"})
			return
		}
	}
	in, ok := parseForm(r)
	if !ok {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(errorResponse{Errors: "invalid or missing fields"})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(calculate(in))
}

func handleCalculator(w http.ResponseWriter, r *http.Request) {
	t, err := template.ParseFiles("templates/calculator.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	_ = t.Execute(w, nil)
}

func main() {
	http.HandleFunc("/", handleCalculator)
	http.HandleFunc("/submit", handleSubmit)
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	_ = http.ListenAndServe(":8080", nil)
}
