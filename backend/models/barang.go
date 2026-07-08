// models/barang.go
package models
import "errors"

type Barang struct {
	ID    uint    `json:"id" gorm:"primaryKey"`
	Nama  string  `json:"nama"`
	Stok  int     `json:"stok"`
	Harga float64 `json:"harga"`
}

// Validate adalah fungsi untuk mengecek logika bisnis
func (b *Barang) Validate() error {
	if b.Nama == "" {
		return errors.New("nama barang wajib diisi")
	}
	if b.Stok < 0 {
		return errors.New("stok tidak boleh negatif")
	}
	if b.Harga <= 0 {
		return errors.New("harga harus lebih dari 0")
	}
	return nil
}