// Package resources provides utilities for safe resource management in loops.
// It leverages Go 1.23+ range over func to automatically cleanup resources
// at the end of each iteration.
package resources

import (
	"fmt"
	"io"
	"iter"
)

// Each opens resources sequentially and closes them at the end of each iteration.
// If open returns an error, it panics. Use EachErr for explicit error handling.
func Each[T io.Closer, U any](items []U, open func(U) (T, error)) iter.Seq[T] {
	return func(yield func(T) bool) {
		for _, item := range items {
			resource, err := open(item)
			if err != nil {
				panic(fmt.Errorf("resources.Each: failed to open resource: %w", err))
			}

			cont := true
			func() {
				defer resource.Close()
				cont = yield(resource)
			}()
			if !cont {
				return
			}
		}
	}
}

// EachErr opens resources sequentially and yields both the resource and any error.
// Resources are closed at the end of each iteration.
// This is for explicit error handling where the caller wants to see all errors.
func EachErr[T io.Closer, U any](items []U, open func(U) (T, error)) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		for _, item := range items {
			resource, err := open(item)
			if err != nil {
				var zero T
				if !yield(zero, err) {
					return
				}
				continue
			}

			cont := true
			func() {
				defer resource.Close()
				cont = yield(resource, nil)
			}()
			if !cont {
				return
			}
		}
	}
}

// EachFunc opens resources sequentially with a custom cleanup function.
// If open returns an error, it panics. Use EachFuncErr for explicit error handling.
func EachFunc[T any, U any](items []U, open func(U) (T, error), cleanup func(T)) iter.Seq[T] {
	return func(yield func(T) bool) {
		for _, item := range items {
			resource, err := open(item)
			if err != nil {
				panic(fmt.Errorf("resources.EachFunc: failed to open resource: %w", err))
			}

			cont := true
			func() {
				defer cleanup(resource)
				cont = yield(resource)
			}()
			if !cont {
				return
			}
		}
	}
}

// EachFuncErr opens resources sequentially with a custom cleanup function and yields errors.
// Resources are cleaned up at the end of each iteration.
func EachFuncErr[T any, U any](items []U, open func(U) (T, error), cleanup func(T)) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		for _, item := range items {
			resource, err := open(item)
			if err != nil {
				var zero T
				if !yield(zero, err) {
					return
				}
				continue
			}

			cont := true
			func() {
				defer cleanup(resource)
				cont = yield(resource, nil)
			}()
			if !cont {
				return
			}
		}
	}
}

// Use opens a single resource, executes fn, and closes the resource.
// If err is not nil, the resource is not used and err is returned.
// Any error from fn is returned; Close errors are ignored.
func Use[T io.Closer](resource T, err error, fn func(T) error) error {
	if err != nil {
		return err
	}
	defer resource.Close()
	return fn(resource)
}

// UseFunc opens a single resource, executes fn, and calls cleanup.
// If err is not nil, the resource is not used and err is returned.
// Any error from fn is returned.
func UseFunc[T any](resource T, err error, fn func(T) error, cleanup func(T)) error {
	if err != nil {
		return err
	}
	defer cleanup(resource)
	return fn(resource)
}
