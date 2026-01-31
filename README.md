# resources

Go library for safe resource management in loops using Go 1.23+ range over func.

## Installation

```bash
go get github.com/mickamy/resources
```

## Usage

### Each - io.Closer resources

```go
paths := []string{"file1.txt", "file2.txt", "file3.txt"}

for f := range resources.Each(paths, os.Open) {
    // f is automatically closed at the end of each iteration
    data, _ := io.ReadAll(f)
    fmt.Println(string(data))
}
```

If `open` returns an error, `Each` panics. Use `EachErr` for explicit error handling:

```go
for f, err := range resources.EachErr(paths, os.Open) {
    if err != nil {
        log.Printf("failed to open: %v", err)
        continue
    }
    // use f
}
```

### EachFunc - Custom cleanup

For resources that don't implement `io.Closer`:

```go
serverIDs := []int{1, 2, 3}

connect := func (id int) (*Connection, error) {
    return Connect(id)
}

for conn := range resources.EachFunc(serverIDs, connect, (*Connection).Disconnect) {
    conn.Send("hello")
}
```

Use `EachFuncErr` for explicit error handling.

### Use - Single resource

```go
f, err := os.Open("file.txt")
err = resources.Use(f, err, func (f *os.File) error {
    // use f
    return nil
})
// f is closed
```

For custom cleanup:

```go
conn, err := Connect()
err = resources.UseFunc(conn, err, func (c *Connection) error {
    return c.Send("hello")
}, (*Connection).Disconnect)
```

## API

| Function                                      | Description                                   |
|-----------------------------------------------|-----------------------------------------------|
| `Each[T io.Closer, U any](items, open)`       | Iterate with auto-close. Panics on error.     |
| `EachErr[T io.Closer, U any](items, open)`    | Iterate with auto-close. Yields errors.       |
| `EachFunc[T, U any](items, open, cleanup)`    | Iterate with custom cleanup. Panics on error. |
| `EachFuncErr[T, U any](items, open, cleanup)` | Iterate with custom cleanup. Yields errors.   |
| `Use[T io.Closer](resource, err, fn)`         | Use single resource with auto-close.          |
| `UseFunc[T any](resource, err, fn, cleanup)`  | Use single resource with custom cleanup.      |

## Features

- Resources are closed even on `break` or `panic`
- Clean API leveraging Go 1.23+ iterators
- Zero dependencies

## License

[MIT](./LICENSE)
