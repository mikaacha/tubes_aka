package main

import (
	"encoding/json"
	"math/big"
	"net/http"
)

type StrukturRespon struct {
	N           int     `json:"n"`
	WaktuIter   float64 `json:"iter_ms"`
	WaktuRekur  float64 `json:"recur_ms"`
	JumlahDigit int     `json:"digits"`
	HasilSama   bool    `json:"match"`
	Mode        string  `json:"mode"`
	JumlahUlang int     `json:"repeats"`
}

func UbahStringKeAngka(s string) int {
	if len(s) == 0 {
		return 0
	}
	hasil := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < '0' || c > '9' {
			return 0
		}
		hasil = hasil*10 + int(c-'0')
	}
	return hasil
}

// /api/bench?n=17000&mode=both
func ApiBenchmark(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	nStr := r.URL.Query().Get("n")
	mode := r.URL.Query().Get("mode")
	if mode == "" {
		mode = "both"
	}
	if mode != "iterative" && mode != "recursive" && mode != "both" {
		mode = "both"
	}

	n := UbahStringKeAngka(nStr)
	if n < 1 {
		n = 100
	}
	if n > 17000 {
		n = 17000
	}

	ulang := BerapaKaliUlang(n)

	waktuIter := -1.0
	waktuRekur := -1.0
	var resIter, resRecur *big.Int

	if mode == "both" {
		waktuIter, waktuRekur, resIter, resRecur = UkurKedua(n)
	} else if mode == "iterative" {
		waktuIter, resIter = UkurWaktuIteratif(n)
	} else if mode == "recursive" {
		waktuRekur, resRecur = UkurWaktuRekursif(n)
	}

	jumlahDigit := 0
	hasilSama := true

	if mode == "iterative" && resIter != nil {
		jumlahDigit = len(resIter.String())
	} else if mode == "recursive" && resRecur != nil {
		jumlahDigit = len(resRecur.String())
	} else if resIter != nil && resRecur != nil {
		hasilSama = resIter.Cmp(resRecur) == 0
		jumlahDigit = len(resIter.String())
	}

	json.NewEncoder(w).Encode(StrukturRespon{
		N:           n,
		WaktuIter:   waktuIter,
		WaktuRekur:  waktuRekur,
		JumlahDigit: jumlahDigit,
		HasilSama:   hasilSama,
		Mode:        mode,
		JumlahUlang: ulang,
	})
}
