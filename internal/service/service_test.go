package service

import (
	"context"
	"testing"

	"github.com/example/url-shortener/internal/domain"
	memorystore "github.com/example/url-shortener/internal/store/memory"
)

type stubGenerator struct {
	code string
}

func (g stubGenerator) Generate() (string, error) {
	return g.code, nil
}

func TestShorten_ReturnsSameCodeForSameURL(t *testing.T) {
	store := memorystore.New()
	svc := New(store, stubGenerator{code: "Abc123_xYz"})

	first, err := svc.Shorten(context.Background(), "https://example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	second, err := svc.Shorten(context.Background(), "https://example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if first.Code != second.Code {
		t.Fatalf("expected same code, got %s and %s", first.Code, second.Code)
	}
}

func TestShorten_InvalidURL(t *testing.T) {
	store := memorystore.New()
	svc := New(store, stubGenerator{code: "Abc123_xYz"})

	_, err := svc.Shorten(context.Background(), "bad-url")
	if err == nil {
		t.Fatal("expected error for invalid url")
	}
}

func TestResolve_NotFound(t *testing.T) {
	store := memorystore.New()
	svc := New(store, stubGenerator{code: "Abc123_xYz"})

	_, err := svc.Resolve(context.Background(), "unknowncode")
	if err == nil {
		t.Fatal("expected not found error")
	}
	if err != domain.ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
