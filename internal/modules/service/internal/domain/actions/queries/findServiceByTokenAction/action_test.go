package findServiceByTokenAction

import (
	"context"
	"errors"
	"slogger/internal/modules/service/internal/domain/services/tokenCache"
	serviceErrors "slogger/internal/modules/service/internal/errors"
	"slogger/internal/modules/service/internal/objects"
	"slogger/internal/modules/service/internal/parameters"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type fakeRawServiceRepo struct {
	calls atomic.Int32
	fn    func(ctx context.Context, params *parameters.FindServiceParams) (*objects.RawService, error)
}

func (f *fakeRawServiceRepo) FindOne(ctx context.Context, params *parameters.FindServiceParams) (*objects.RawService, error) {
	f.calls.Add(1)
	return f.fn(ctx, params)
}

func (f *fakeRawServiceRepo) FindMany(context.Context, *parameters.FindServiceParams) ([]*objects.RawService, error) {
	return nil, nil
}

func (f *fakeRawServiceRepo) Count(context.Context, *parameters.FindServiceParams) (int64, error) {
	return 0, nil
}

func (f *fakeRawServiceRepo) MaxPosition(context.Context) (int, error) {
	return 0, nil
}

func TestHandleRejectsEmptyTokenWithoutQueryingRepository(t *testing.T) {
	repo := &fakeRawServiceRepo{
		fn: func(context.Context, *parameters.FindServiceParams) (*objects.RawService, error) {
			return nil, nil
		},
	}

	action := New(repo, tokenCache.New(time.Minute))

	id, err := action.Handle(context.Background(), "")
	if id != 0 || err == nil {
		t.Fatalf("expected not-found error for empty token, got id=%d err=%v", id, err)
	}
	if !err.IsNotFound() {
		t.Fatalf("expected IsNotFound()=true for empty token, got error=%q", err.Error())
	}
	if err.Error() == "service: unknown error" {
		t.Fatalf("empty token produced unknown error: %q", err.Error())
	}
	if repo.calls.Load() != 0 {
		t.Fatalf("empty token should not query repository, calls=%d", repo.calls.Load())
	}
}

func TestHandleCachesFoundTokenUntilExpiry(t *testing.T) {
	repo := &fakeRawServiceRepo{
		fn: func(_ context.Context, params *parameters.FindServiceParams) (*objects.RawService, error) {
			if params != nil && params.ApiToken != nil && *params.ApiToken == "secret" {
				return objects.NewRawService(42, "Service", "key", "secret", 1, nil, nil), nil
			}
			return nil, nil
		},
	}

	action := New(repo, tokenCache.New(40*time.Millisecond))

	id, err := action.Handle(context.Background(), "secret")
	if err != nil || id != 42 {
		t.Fatalf("first lookup failed: id=%d err=%v", id, err)
	}

	id, err = action.Handle(context.Background(), "secret")
	if err != nil || id != 42 {
		t.Fatalf("cached lookup failed: id=%d err=%v", id, err)
	}
	if repo.calls.Load() != 1 {
		t.Fatalf("expected 1 repo call while cached, got %d", repo.calls.Load())
	}

	time.Sleep(60 * time.Millisecond)

	id, err = action.Handle(context.Background(), "secret")
	if err != nil || id != 42 {
		t.Fatalf("post-expiry lookup failed: id=%d err=%v", id, err)
	}
	if repo.calls.Load() != 2 {
		t.Fatalf("expected 2 repo calls after TTL expiry, got %d", repo.calls.Load())
	}
}

func TestHandleDoesNotCacheErrorsOrNotFound(t *testing.T) {
	dbErr := errors.New("mysql down")
	var fail atomic.Bool
	fail.Store(true)

	repo := &fakeRawServiceRepo{
		fn: func(_ context.Context, params *parameters.FindServiceParams) (*objects.RawService, error) {
			if fail.Load() {
				return nil, dbErr
			}
			if params != nil && params.ApiToken != nil && *params.ApiToken == "missing" {
				return nil, nil
			}
			return objects.NewRawService(7, "Service", "key", "ok", 1, nil, nil), nil
		},
	}

	action := New(repo, tokenCache.New(time.Minute))

	if _, err := action.Handle(context.Background(), "ok"); err == nil || err.IsNotFound() || !errors.Is(err.GetInternalError(), dbErr) {
		t.Fatalf("expected internal db error, got %v", err)
	}

	fail.Store(false)

	if id, err := action.Handle(context.Background(), "ok"); err != nil || id != 7 {
		t.Fatalf("expected recovery after db error, got id=%d err=%v", id, err)
	}

	if _, err := action.Handle(context.Background(), "missing"); err == nil || !err.IsNotFound() || err.GetNotFoundToken() != "missing" {
		t.Fatalf("expected not-found error, got %v", err)
	}

	if serviceErrors.Internal(nil) != nil {
		t.Fatal("Internal(nil) must return nil")
	}
}

func TestHandleConcurrentAccess(t *testing.T) {
	repo := &fakeRawServiceRepo{
		fn: func(context.Context, *parameters.FindServiceParams) (*objects.RawService, error) {
			return objects.NewRawService(9, "Service", "key", "tok", 1, nil, nil), nil
		},
	}

	action := New(repo, tokenCache.New(time.Second))

	var wg sync.WaitGroup
	for range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 20 {
				id, err := action.Handle(context.Background(), "tok")
				if err != nil || id != 9 {
					t.Errorf("unexpected result: id=%d err=%v", id, err)
				}
			}
		}()
	}
	wg.Wait()
}
