package service

import (
	"context"
	"errors"
	"testing"

	"practice/internal/repository"
)

type fakeStore struct{ saved []repository.Calculation }

func (f *fakeStore) Save(_ context.Context, c repository.Calculation) error {
	f.saved = append(f.saved, c)
	return nil
}

func (f *fakeStore) Latest(context.Context) ([]repository.Calculation, error) {
	return f.saved, nil
}

func TestApplySavesResult(t *testing.T) {
	store := &fakeStore{}
	discount, final, err := Calculator{Store: store}.Apply(context.Background(), 500, 10)
	if err != nil || discount != 50 || final != 450 || len(store.saved) != 1 {
		t.Fatalf("got %v %v, err %v, saved %d", discount, final, err, len(store.saved))
	}
}

func TestApplyDoesNotSaveInvalid(t *testing.T) {
	store := &fakeStore{}
	_, _, err := Calculator{Store: store}.Apply(context.Background(), 500, 101)
	if !errors.Is(err, ErrInvalid) || len(store.saved) != 0 {
		t.Fatalf("err %v, saved %d", err, len(store.saved))
	}
}
