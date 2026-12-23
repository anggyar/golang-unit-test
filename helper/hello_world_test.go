package helper

import (
	"fmt"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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

func TestHelloWorldAssert(t *testing.T) {
	result := HelloWorld("Anggyar")
	assert.Equal(t, "Hello Anggyar", result, "Result must be 'Hello Anggyar'")
	fmt.Println("TestHelloWorldAssert done")
}

func TestHelloWorldRequire(t *testing.T) {
	result := HelloWorld("Anggyar")
	require.Equal(t, "Hello Anggyar", result, "Result must be 'Hello Anggyar'")
	fmt.Println("TestHelloWorldRequire done")
}

func TestSkip(t *testing.T) {
	if runtime.GOOS == "darwin" {
		t.Skip("Can't run test in Mac OS")
	}

	result := HelloWorld("Anggyar")
	require.Equal(t, "Hello Anggyar", result, "Result must be 'Hello Anggyar'")

}

func TestMain(m *testing.M) {
	// Before
	fmt.Println("Before Unit Test")

	m.Run()

	// After
	fmt.Println("After Unit Test")
}

func TestSubTest(t *testing.T) {
	t.Run("Anggyar", func(t *testing.T) {
		result := HelloWorld("Anggyar")
		require.Equal(t, "Hello Anggyar", result, "Result must be 'Hello Anggyar'")
	})
	t.Run("Muhammad", func(t *testing.T) {
		result := HelloWorld("Muhammad")
		require.Equal(t, "Hello Muhammad", result, "Result must be 'Hello Muhammad'")
	})
}
