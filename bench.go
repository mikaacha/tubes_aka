package main

import (
	"math"
	"math/big"
	"time"
)

func FaktorialIteratif(n int) *big.Int {
	hasil := big.NewInt(1)
	for i := 2; i <= n; i++ {
		hasil.Mul(hasil, big.NewInt(int64(i)))
	}
	return hasil
}

func FaktorialRekursif(n int) *big.Int {
	if n <= 1 {
		return big.NewInt(1)
	}
	hasil := FaktorialRekursif(n - 1)
	return hasil.Mul(hasil, big.NewInt(int64(n)))
}

func BerapaKaliUlang(n int) int {
	if n <= 100 {
		return 10000
	} else if n <= 250 {
		return 200
	} else if n <= 500 {
		return 50
	} else if n <= 1000 {
		return 10
	} else if n <= 2500 {
		return 3
	}
	return 1
}

func UkurWaktuIteratif(n int) (float64, *big.Int) {
	ulang := BerapaKaliUlang(n)
	if ulang >= 2 {
		_ = FaktorialIteratif(n)
	}

	var hasil *big.Int
	var best int64 = math.MaxInt64
	for i := 0; i < ulang; i++ {
		mulai := time.Now()
		hasil = FaktorialIteratif(n)
		d := time.Since(mulai).Nanoseconds()
		if d < best {
			best = d
		}
	}
	return float64(best) / 1e6, hasil
}

func UkurWaktuRekursif(n int) (float64, *big.Int) {
	ulang := BerapaKaliUlang(n)
	if ulang >= 2 {
		_ = FaktorialRekursif(n)
	}

	var hasil *big.Int
	var best int64 = math.MaxInt64
	for i := 0; i < ulang; i++ {
		mulai := time.Now()
		hasil = FaktorialRekursif(n)
		d := time.Since(mulai).Nanoseconds()
		if d < best {
			best = d
		}
	}
	return float64(best) / 1e6, hasil
}

// UkurKedua mengukur bergantian (iter, rek, rek, iter) lalu ambil minimum
// supaya bias urutan/cache tidak membuat salah satu selalu terlihat lebih cepat.
func UkurKedua(n int) (float64, float64, *big.Int, *big.Int) {
	ulang := BerapaKaliUlang(n)
	if ulang < 1 {
		ulang = 1
	}

	_ = FaktorialIteratif(n)
	_ = FaktorialRekursif(n)

	var bestIter int64 = math.MaxInt64
	var bestRecur int64 = math.MaxInt64
	var resIter *big.Int
	var resRecur *big.Int
	var mulai time.Time
	var d int64

	for i := 0; i < ulang; i++ {
		if i%2 == 0 {
			mulai = time.Now()
			resIter = FaktorialIteratif(n)
			d = time.Since(mulai).Nanoseconds()
			if d < bestIter {
				bestIter = d
			}

			mulai = time.Now()
			resRecur = FaktorialRekursif(n)
			d = time.Since(mulai).Nanoseconds()
			if d < bestRecur {
				bestRecur = d
			}
		} else {
			mulai = time.Now()
			resRecur = FaktorialRekursif(n)
			d = time.Since(mulai).Nanoseconds()
			if d < bestRecur {
				bestRecur = d
			}

			mulai = time.Now()
			resIter = FaktorialIteratif(n)
			d = time.Since(mulai).Nanoseconds()
			if d < bestIter {
				bestIter = d
			}
		}
	}

	return float64(bestIter) / 1e6, float64(bestRecur) / 1e6, resIter, resRecur
}
