package helper

import (
	"fmt"
	"testing"
)

func TestHelloWorld(t *testing.T) {
	result := HelloWorld("Anggyar")

	if result != "Hello Anggyar" {
		t.Error("Result must be 'Hello Anggyar'")
	}

	fmt.Println("TestHelloWorld done")
}

func TestHelloWorldDuplicate(t *testing.T) {
	result := HelloWorld("Duplicate")

	if result != "Hello Duplicate" {
		t.Fatal("Result must be 'Hello Duplicate'")
	}

	fmt.Println("TestHelloWorldDuplicate done")
}
