package main

import (
	"math/big"
	"time"
)

var PenampungHasil *big.Int

// FaktorialIteratif: hitung n! pakai loop + math/big.
// T(n) = 1 + (n-1) + 1 = n + 1 -> O(n)
func FaktorialIteratif(n int) *big.Int {
	hasil := big.NewInt(1)
	for i := 2; i <= n; i++ {
		hasil.Mul(hasil, big.NewInt(int64(i)))
	}
	return hasil
}

// FaktorialRekursif: hitung n! pakai rekursi + math/big.
// T(n) = T(n-1) + 1, T(1) = 1 -> O(n)
func FaktorialRekursif(n int) *big.Int {
	if n <= 1 {
		return big.NewInt(1)
	}
	sebelumnya := FaktorialRekursif(n - 1)
	hasil := big.NewInt(int64(n))
	hasil.Mul(hasil, sebelumnya)
	return hasil
}

// BerapaKaliUlang: makin besar n, makin sedikit ulang.
func BerapaKaliUlang(n int) int {
	if n <= 10 {
		return 500
	} else if n <= 25 {
		return 200
	} else if n <= 50 {
		return 100
	} else if n <= 100 {
		return 50
	} else if n <= 250 {
		return 20
	} else if n <= 500 {
		return 10
	} else if n <= 1000 {
		return 5
	} else if n <= 2500 {
		return 3
	}
	return 1
}

func UkurWaktuIteratif(n int) float64 {
	ulang := BerapaKaliUlang(n)

	if ulang >= 2 {
		PenampungHasil = FaktorialIteratif(n)
	}

	mulai := time.Now()
	for i := 0; i < ulang; i++ {
		PenampungHasil = FaktorialIteratif(n)
	}
	durasi := time.Since(mulai)

	return float64(durasi.Nanoseconds()) / float64(ulang) / 1e6
}

func UkurWaktuRekursif(n int) float64 {
	ulang := BerapaKaliUlang(n)

	if ulang >= 2 {
		PenampungHasil = FaktorialRekursif(n)
	}

	mulai := time.Now()
	for i := 0; i < ulang; i++ {
		PenampungHasil = FaktorialRekursif(n)
	}
	durasi := time.Since(mulai)

	return float64(durasi.Nanoseconds()) / float64(ulang) / 1e6
}
