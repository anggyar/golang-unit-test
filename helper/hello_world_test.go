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

func TestTableHelloWorld(t *testing.T) {
	tests := []struct {
		name     string
		request  string
		expected string
	}{
		{
			name:     "Anggyar",
			request:  "Anggyar",
			expected: "Hello Anggyar",
		},
		{
			name:     "Muhammad",
			request:  "Muhammad",
			expected: "Hello Muhammad",
		},
		{
			name:     "Udin",
			request:  "Udin",
			expected: "Hello Udin",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := HelloWorld(test.request)
			require.Equal(t, test.expected, result)
		})
	}
}

func BenchmarkHelloWorld(b *testing.B) {
	for i := 0; i < b.N; i++ {
		HelloWorld("Anggyar")
	}
}

func BenchmarkHelloWorldPrayoga(b *testing.B) {
	for b.Loop() {
		HelloWorld("Prayoga")
	}
}

func BenchmarkSub(b *testing.B) {
	b.Run("Anggyar", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			HelloWorld("Anggyar")
		}
	})
	b.Run("Prayoga", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			HelloWorld("Prayoga")
		}
	})
}

func BenchmarkTable(b *testing.B) {
	benchmark := []struct {
		name    string
		request string
	}{
		{
			name:    "Anggyar",
			request: "Anggyar",
		},
		{
			name:    "Prayoga",
			request: "Prayoga",
		},
		{
			name:    "Muhammad",
			request: "Muhammad",
		},
	}

	for _, bench := range benchmark {
		b.Run(bench.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				HelloWorld(bench.request)
			}
		})
	}
}
