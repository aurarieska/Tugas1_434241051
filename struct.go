package main
import "fmt"

// Struct Student
type StudentData struct {
	ID       int
	Name     string
	Grade    float64
	IsActive bool
}

// mengembalikan informasi lengkap student
func (s StudentData) GetInfo() string {
	return fmt.Sprintf(
		"ID: %d, Name: %s, Grade: %.2f, IsActive: %t",
		s.ID,
		s.Name,
		s.Grade,
		s.IsActive,
	)
}

// memperbarui nilai
func (s *StudentData) UpdateGrade(grade float64) {
	s.Grade = grade
}

// mengubah status menjadi aktif
func (s *StudentData) Activate() {
	s.IsActive = true
}

// mengubah status menjadi tidak aktif
func (s *StudentData) Deactivate() {
	s.IsActive = false
}

func Struct() {
	fmt.Println("4. Struct")

	student := StudentData{
		ID:       1,
		Name:     "Budi",
		Grade:    80,
		IsActive: true,
	}

	fmt.Println("Data awal:")
	fmt.Println(student.GetInfo())

	student.UpdateGrade(90)
	fmt.Println("Setelah UpdateGrade:")
	fmt.Println(student.GetInfo())

	student.Deactivate()
	fmt.Println("Setelah Deactivate:")
	fmt.Println(student.GetInfo())

	student.Activate()
	fmt.Println("Setelah Activate:")
	fmt.Println(student.GetInfo())
}