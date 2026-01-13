package main

import "fmt"

func main() {
	n := 2

	_, msg := isPrime(n)
	fmt.Println(msg)
}

func isPrime(number int) (bool, string) {
	// 0 and 1 are not one by definition
	if number == 0 || number == 1 {
		return false, fmt.Sprintf("%d is not prime, by definition", number)
	}

	if number < 0 {
		return false, "Negative numbers are not prime by definition"
	}

	// use modulus operator repeatedly to see if it's prime
	for i := 2; i <= number/2; i++ {
		if number%i == 0 {
			// not a prime number
			return false, fmt.Sprintf("%d is not prime because it's divisible by %d", number, i)
		}
	}

	return true, fmt.Sprintf("%d is a prime number", number)
}
