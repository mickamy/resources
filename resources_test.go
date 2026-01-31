package resources

import (
	"errors"
	"io"
	"testing"
)

// mockCloser tracks whether Close was called
type mockCloser struct {
	id     int
	closed bool
}

func (m *mockCloser) Close() error {
	m.closed = true
	return nil
}

// mockResource for custom cleanup testing
type mockResource struct {
	id        int
	cleanedUp bool
}

func TestEach_AllResourcesClosed(t *testing.T) {
	t.Parallel()

	items := []int{1, 2, 3}
	resources := make([]*mockCloser, 0)

	open := func(id int) (io.Closer, error) {
		m := &mockCloser{id: id}
		resources = append(resources, m)
		return m, nil
	}

	count := 0
	for _ = range Each(items, open) {
		count++
	}

	if count != 3 {
		t.Errorf("expected 3 iterations, got %d", count)
	}

	for i, r := range resources {
		if !r.closed {
			t.Errorf("resource %d was not closed", i)
		}
	}
}

func TestEach_BreakClosesCurrentResource(t *testing.T) {
	t.Parallel()

	items := []int{1, 2, 3}
	resources := make([]*mockCloser, 0)

	open := func(id int) (io.Closer, error) {
		m := &mockCloser{id: id}
		resources = append(resources, m)
		return m, nil
	}

	count := 0
	for _ = range Each(items, open) {
		count++
		if count == 2 {
			break
		}
	}

	if count != 2 {
		t.Errorf("expected 2 iterations, got %d", count)
	}

	// First two resources should be closed
	for i := 0; i < 2; i++ {
		if !resources[i].closed {
			t.Errorf("resource %d was not closed", i)
		}
	}

	// Third resource should not have been opened
	if len(resources) != 2 {
		t.Errorf("expected 2 resources opened, got %d", len(resources))
	}
}

func TestEach_PanicClosesResource(t *testing.T) {
	t.Parallel()

	items := []int{1}
	var resource *mockCloser

	open := func(id int) (io.Closer, error) {
		resource = &mockCloser{id: id}
		return resource, nil
	}

	defer func() {
		recover()
		if !resource.closed {
			t.Error("resource was not closed after panic")
		}
	}()

	for _ = range Each(items, open) {
		panic("test panic")
	}
}

func TestEach_ErrorPanics(t *testing.T) {
	t.Parallel()

	items := []int{1, 2, 3}
	openErr := errors.New("open error")

	open := func(id int) (io.Closer, error) {
		if id == 2 {
			return nil, openErr
		}
		return &mockCloser{id: id}, nil
	}

	defer func() {
		r := recover()
		if r == nil {
			t.Error("expected panic on error")
		}
		if !errors.Is(r.(error), openErr) {
			t.Errorf("expected open error, got %v", r)
		}
	}()

	for _ = range Each(items, open) {
		// should panic on second item
	}
}

func TestEachErr_YieldsErrors(t *testing.T) {
	t.Parallel()

	items := []int{1, 2, 3}
	openErr := errors.New("open error")

	open := func(id int) (io.Closer, error) {
		if id == 2 {
			return nil, openErr
		}
		return &mockCloser{id: id}, nil
	}

	var errs []error
	count := 0
	for r, err := range EachErr(items, open) {
		count++
		if err != nil {
			errs = append(errs, err)
			continue
		}
		_ = r
	}

	if count != 3 {
		t.Errorf("expected 3 iterations, got %d", count)
	}

	if len(errs) != 1 {
		t.Errorf("expected 1 error, got %d", len(errs))
	}

	if !errors.Is(errs[0], openErr) {
		t.Errorf("expected open error, got %v", errs[0])
	}
}

func TestEachFunc_CustomCleanup(t *testing.T) {
	t.Parallel()

	items := []int{1, 2, 3}
	resources := make([]*mockResource, 0)

	open := func(id int) (*mockResource, error) {
		m := &mockResource{id: id}
		resources = append(resources, m)
		return m, nil
	}

	cleanup := func(r *mockResource) {
		r.cleanedUp = true
	}

	count := 0
	for _ = range EachFunc(items, open, cleanup) {
		count++
	}

	if count != 3 {
		t.Errorf("expected 3 iterations, got %d", count)
	}

	for i, r := range resources {
		if !r.cleanedUp {
			t.Errorf("resource %d was not cleaned up", i)
		}
	}
}

func TestEachFuncErr_CustomCleanupWithErrors(t *testing.T) {
	t.Parallel()

	items := []int{1, 2, 3}
	resources := make([]*mockResource, 0)
	openErr := errors.New("open error")

	open := func(id int) (*mockResource, error) {
		if id == 2 {
			return nil, openErr
		}
		m := &mockResource{id: id}
		resources = append(resources, m)
		return m, nil
	}

	cleanup := func(r *mockResource) {
		r.cleanedUp = true
	}

	var errs []error
	count := 0
	for r, err := range EachFuncErr(items, open, cleanup) {
		count++
		if err != nil {
			errs = append(errs, err)
			continue
		}
		_ = r
	}

	if count != 3 {
		t.Errorf("expected 3 iterations, got %d", count)
	}

	if len(errs) != 1 {
		t.Errorf("expected 1 error, got %d", len(errs))
	}

	for i, r := range resources {
		if !r.cleanedUp {
			t.Errorf("resource %d was not cleaned up", i)
		}
	}
}

func TestUse_Success(t *testing.T) {
	t.Parallel()

	m := &mockCloser{id: 1}

	var called bool
	err := Use[io.Closer](m, nil, func(r io.Closer) error {
		called = true
		return nil
	})

	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	if !called {
		t.Error("fn was not called")
	}

	if !m.closed {
		t.Error("resource was not closed")
	}
}

func TestUse_OpenError(t *testing.T) {
	t.Parallel()

	openErr := errors.New("open error")

	var called bool
	err := Use[io.Closer](nil, openErr, func(r io.Closer) error {
		called = true
		return nil
	})

	if !errors.Is(err, openErr) {
		t.Errorf("expected open error, got %v", err)
	}

	if called {
		t.Error("fn should not have been called")
	}
}

func TestUse_FnError(t *testing.T) {
	t.Parallel()

	m := &mockCloser{id: 1}
	fnErr := errors.New("fn error")

	err := Use[io.Closer](m, nil, func(r io.Closer) error {
		return fnErr
	})

	if !errors.Is(err, fnErr) {
		t.Errorf("expected fn error, got %v", err)
	}

	if !m.closed {
		t.Error("resource was not closed even after fn error")
	}
}

func TestUseFunc_Success(t *testing.T) {
	t.Parallel()

	m := &mockResource{id: 1}

	var called bool
	err := UseFunc(m, nil, func(r *mockResource) error {
		called = true
		return nil
	}, func(r *mockResource) {
		r.cleanedUp = true
	})

	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	if !called {
		t.Error("fn was not called")
	}

	if !m.cleanedUp {
		t.Error("resource was not cleaned up")
	}
}

func TestUseFunc_OpenError(t *testing.T) {
	t.Parallel()

	openErr := errors.New("open error")

	var called bool
	var cleanedUp bool
	err := UseFunc[*mockResource](nil, openErr, func(r *mockResource) error {
		called = true
		return nil
	}, func(r *mockResource) {
		cleanedUp = true
	})

	if !errors.Is(err, openErr) {
		t.Errorf("expected open error, got %v", err)
	}

	if called {
		t.Error("fn should not have been called")
	}

	if cleanedUp {
		t.Error("cleanup should not have been called")
	}
}

func TestUseFunc_FnError(t *testing.T) {
	t.Parallel()

	m := &mockResource{id: 1}
	fnErr := errors.New("fn error")

	err := UseFunc(m, nil, func(r *mockResource) error {
		return fnErr
	}, func(r *mockResource) {
		r.cleanedUp = true
	})

	if !errors.Is(err, fnErr) {
		t.Errorf("expected fn error, got %v", err)
	}

	if !m.cleanedUp {
		t.Error("resource was not cleaned up even after fn error")
	}
}
