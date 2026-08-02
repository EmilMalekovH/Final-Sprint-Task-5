package personaldata

import "fmt"

// Personal содержит данные пользователя.
type Personal struct {
	Name           string
	Weight, Height float64
}

// Print выводит персональные данные пользователя.
func (p Personal) Print() {
	fmt.Printf("Имя: %s\n", p.Name)
	fmt.Printf("Вес: %.2f\n", p.Weight)
	fmt.Printf("Рост: %.2f\n", p.Height)
}
