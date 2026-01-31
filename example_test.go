package resources_test

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/mickamy/resources"
)

func Example_each() {
	// Simulate file paths
	paths := []string{"file1.txt", "file2.txt", "file3.txt"}

	// Mock file opener that returns a ReadCloser
	openFile := func(path string) (io.Closer, error) {
		return io.NopCloser(strings.NewReader("content of " + path)), nil
	}

	// Each file is automatically closed after each iteration
	for f := range resources.Each(paths, openFile) {
		// Use the file
		content, _ := io.ReadAll(f.(io.Reader))
		fmt.Println(string(content))
	}

	// Output:
	// content of file1.txt
	// content of file2.txt
	// content of file3.txt
}

func Example_eachErr() {
	paths := []string{"good.txt", "bad.txt", "another.txt"}

	openFile := func(path string) (io.Closer, error) {
		if path == "bad.txt" {
			return nil, errors.New("cannot open bad.txt")
		}
		return io.NopCloser(strings.NewReader("content of " + path)), nil
	}

	for f, err := range resources.EachErr(paths, openFile) {
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			continue
		}
		content, _ := io.ReadAll(f.(io.Reader))
		fmt.Println(string(content))
	}

	// Output:
	// content of good.txt
	// Error: cannot open bad.txt
	// content of another.txt
}

// Connection simulates a resource with custom cleanup
type Connection struct {
	id int
}

func (c *Connection) Disconnect() {
	fmt.Printf("Disconnected %d\n", c.id)
}

func Example_eachFunc() {
	serverIDs := []int{1, 2, 3}

	connect := func(id int) (*Connection, error) {
		fmt.Printf("Connected to %d\n", id)
		return &Connection{id: id}, nil
	}

	disconnect := func(c *Connection) {
		c.Disconnect()
	}

	for conn := range resources.EachFunc(serverIDs, connect, disconnect) {
		fmt.Printf("Using connection %d\n", conn.id)
	}

	// Output:
	// Connected to 1
	// Using connection 1
	// Disconnected 1
	// Connected to 2
	// Using connection 2
	// Disconnected 2
	// Connected to 3
	// Using connection 3
	// Disconnected 3
}

func Example_use() {
	// Simulate opening a file
	openFile := func() (io.Closer, error) {
		return io.NopCloser(strings.NewReader("file content")), nil
	}

	f, err := openFile()
	err = resources.Use(f, err, func(f io.Closer) error {
		content, _ := io.ReadAll(f.(io.Reader))
		fmt.Println(string(content))
		return nil
	})

	if err != nil {
		fmt.Printf("Error: %v\n", err)
	}

	// Output:
	// file content
}

func Example_useFunc() {
	connect := func() (*Connection, error) {
		fmt.Println("Opening connection")
		return &Connection{id: 42}, nil
	}

	c, err := connect()
	err = resources.UseFunc(c, err, func(c *Connection) error {
		fmt.Printf("Using connection %d\n", c.id)
		return nil
	}, func(c *Connection) {
		c.Disconnect()
	})

	if err != nil {
		fmt.Printf("Error: %v\n", err)
	}

	// Output:
	// Opening connection
	// Using connection 42
	// Disconnected 42
}
