package main

import (
	"bufio"
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
)

// COMMANDS
/*
It's possible to create an alias to shorten the commands

go test -cover
go test -coverprofile=coverage.out .
go tool cover -html=coverage
*/

func Test_isPrime(t *testing.T) {
	// result, msg := isPrime(0)
	// if result {
	// 	t.Errorf("with %d as test parameter, got true, expected false", 0)
	// }

	// if msg != "0 is not prime, by definition" {
	// 	t.Error("wrong message returned:", msg)
	// }
	primeTest := []struct {
		name     string
		testNum  int
		expected bool
		msg      string
	}{
		{"prime", 7, true, "7 is a prime number"},
		{"prime", 0, false, "0 is not prime, by definition"},
		{"not prime", 8, false, "8 is not prime because it's divisible by 2"},
		{"not positive", -1, false, "Negative numbers are not prime by definition"},
	}

	for _, entry := range primeTest {
		result, msg := isPrime(entry.testNum)
		if entry.expected != result {
			t.Errorf("%s: expected %t but got %t", entry.name, entry.expected, result)
		}

		if entry.msg != msg {
			t.Errorf("%s: expected %s but got \n %s", entry.name, entry.msg, msg)
		}
	}
}

func Test_prompt(t *testing.T) {
	// Copy of original stdout
	oldOut := os.Stdout

	read, write, _ := os.Pipe()
	os.Stdout = write

	prompt()
	_ = write.Close()

	os.Stdout = oldOut

	out, _ := io.ReadAll(read)

	if string(out) != "->" {
		t.Errorf("incorrect prompt: expected -> but got %s", string(out))
	}
}

func Test_intro(t *testing.T) {
	// Copy of original stdout
	oldOut := os.Stdout

	read, write, _ := os.Pipe()
	os.Stdout = write

	intro()
	_ = write.Close()

	os.Stdout = oldOut

	out, _ := io.ReadAll(read)

	if !strings.Contains(string(out), "Enter a whole number") {
		t.Errorf("incorrect prompt: expected -> but got %s", string(out))
	}
}

func Test_checkNumbers(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected bool
		msg      string
	}{
		{"prime", "7", true, "7 is a prime number"},
		{"!primeDef", "0", false, "0 is not prime, by definition"},
		{"!prime%", "8", false, "8 is not prime because it's divisible by 2"},
		{"not positive", "-1", false, "Negative numbers are not prime by definition"},
		{"quit", "q", false, ""},
		{"QUIT", "Q", false, ""},
		{"wholeNumber", "8.1", false, "Please enter a whole number!"},
	}

	for _, i := range tests {
		input := strings.NewReader(i.input)
		reader := bufio.NewScanner(input)
		res, _ := checkNumbers(reader)

		if !strings.EqualFold(res, i.msg) {
			t.Errorf("incorrect prompt: expected >> %s /n but got %s", i.msg, string(res))
		}
	}

}

func Test_readUserInput(t *testing.T) {
	// To test this function, we need a channel, and an instance of io.Reader
	testChan := make(chan bool)
	var stdin bytes.Buffer
	stdin.Write([]byte("1\nq\n"))
	// input := strings.NewReader("q")
	go readUserInput(&stdin, testChan)
	<-testChan
	close(testChan)
}
