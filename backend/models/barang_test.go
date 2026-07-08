// models/barang_test.go
package models

import "testing"

func TestBarangValidation(t *testing.T) {
	// Skenario 1: Data Valid
	b1 := Barang{Nama: "Buku", Stok: 10, Harga: 5000}
	if err := b1.Validate(); err != nil {
		t.Errorf("Seharusnya valid, tapi error: %s", err)
	}

	// Skenario 2: Harga Negatif (Seharusnya Error)
	b2 := Barang{Nama: "Pen", Stok: 5, Harga: -100}
	if err := b2.Validate(); err == nil {
		t.Error("Seharusnya error karena harga negatif, tapi malah valid")
	}

	// Skenario 3: Nama Kosong (Seharusnya Error)
	b3 := Barang{Nama: "", Stok: 5, Harga: 1000}
	if err := b3.Validate(); err == nil {
		t.Error("Seharusnya error karena nama kosong, tapi malah valid")
	}
}