package main

import "fmt"

const ebulicaoK = 373.15

func main() {

	tempk := ebulicaoK
	tempC := (tempk - 273.15)

	fmt.Printf("A temperatura de ebulição da água em Kelvin é: %.2f\n que corresponde a: %.2f°C\n", tempk, tempC)
}
