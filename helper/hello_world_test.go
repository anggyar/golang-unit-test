package helper

import "testing"

func TestHelloWorld(t *testing.T) {
	result := HelloWorld("Anggyar")

	if result != "Hello Anggyar" {
		panic("Result is no 'Hello Anggyar'")
	}
}

func TestHelloWorldDuplicate(t *testing.T) {
	result := HelloWorld("Duplicate")

	if result != "Hello Duplicate" {
		panic("Result is no 'Hello Duplicate'")
	}
}
