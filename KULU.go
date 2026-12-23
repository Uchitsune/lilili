package main

import "fmt"

func main() {
    data := []float64{70.0, 55.0, 80.0, 60.0, 90.0}
    var total float64 = 0
    jumlahlulus := 0
    jumlahremedial := 0

    for i, skor := range data {
        total += skor

        if skor >= 65 {
            jumlahlulus++
        } else {
            jumlahremedial++
            fmt.Println("Mahasiswa remedial")
            fmt.Println("Nomor urut:", i+1)
            fmt.Println("Nilai:", skor)
        }
    }

    Ratarata := total / float64(len(data))

    fmt.Println("\nTotal nilai:", total)
    fmt.Println("Rata-rata:", Ratarata)
    fmt.Println("Jumlah lulus:", jumlahlulus)
    fmt.Println("Jumlah remedial:", jumlahremedial)
    fmt.Println("Total mahasiswa:", len(data))
}