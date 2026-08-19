package main
import "fmt"
// swap menukar nilai dua integer melalui pointer
func swap(a, b *int) {
	*a, *b = *b, *a
}
// updateSlice menambahkan item baru ke slice melalui pointer
func updateSlice(s *[]string, newItem string) {
	*s = append(*s, newItem)
}
// swapValue hanya menukar salinan nilai
func swapValue(a, b int) {
	a, b = b, a
}

func Pointer() {
	fmt.Println("3. Pointer")
	fmt.Println("a. Pass by Value")
	a := 10
	b := 20
	fmt.Println("Sebelum:", a, b)
	// Yang dikirim adalah salinan nilai
	swapValue(a, b)
	fmt.Println("Sesudah:", a, b)

	// Pass by Pointer
	fmt.Println("Pass by Pointer")
	x := 10
	y := 20
	fmt.Println("Sebelum:", x, y)
	// kirim alamat variabel
	swap(&x, &y)
	fmt.Println("Sesudah:", x, y)
	fmt.Println("hasil berbeda karena pass by value menukar salinan nilai di memori swap value bukan di pointer, sedangkan pass by pointer menukar nilai di memori asli dengan alamat variabel")
	// Update Slice
	fmt.Println("b. Update Slice melalui Pointer")
	s := []string{"Aura", "Rieska"}
	fmt.Println("Sebelum:", s)
	updateSlice(&s, "Maharani")
	fmt.Println("Sesudah:", s)
}
