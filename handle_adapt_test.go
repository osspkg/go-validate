/*
 *  Copyright (c) 2024-2026 Mikhail Knyazhev <markus621@yandex.com>. All rights reserved.
 *  Use of this source code is governed by a BSD 3-Clause license that can be found in the LICENSE file.
 */

package validate

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestAdaptHandlerFunc(t *testing.T) {
	t.Run("typed conversion and extra options", func(t *testing.T) {
		var got int
		h := AdaptHandlerFunc(func(_ context.Context, value, delta int) error {
			got = value + delta
			return nil
		})
		if err := h(context.Background(), "4", "3", "ignored"); err != nil || got != 7 {
			t.Fatalf("handler = %d, %v; want 7, nil", got, err)
		}
	})
	t.Run("missing option", func(t *testing.T) {
		h := AdaptHandlerFunc(func(_ context.Context, _ int, _ int) error { return nil })
		if err := h(context.Background(), 1); err == nil || !strings.Contains(err.Error(), "missing arguments") {
			t.Fatalf("handler error = %v, want missing-argument error", err)
		}
	})
	t.Run("type mismatch", func(t *testing.T) {
		h := AdaptHandlerFunc(func(_ context.Context, _ int, _ int) error { return nil })
		if err := h(context.Background(), true, 1); err == nil {
			t.Fatal("handler error = nil, want type mismatch")
		}
	})
	t.Run("handler error", func(t *testing.T) {
		want := errors.New("failed")
		h := AdaptHandlerFunc(func(_ context.Context, _ int) error { return want })
		if err := h(context.Background(), 1); !errors.Is(err, want) {
			t.Fatalf("handler error = %v, want %v", err, want)
		}
	})
	t.Run("invalid function", func(t *testing.T) {
		h := AdaptHandlerFunc(42)
		if err := h(context.Background(), 1); err == nil {
			t.Fatal("handler error = nil, want error")
		}
	})
}

/*
goos: linux
goarch: amd64
pkg: go.osspkg.com/validate
cpu: 12th Gen Intel(R) Core(TM) i9-12900KF
Benchmark_ValidateStruct_WithAdapt
Benchmark_ValidateStruct_WithAdapt-24    	 6333072	       188.0 ns/op	     376 B/op	      17 allocs/op
*/
func Benchmark_ValidateStruct_WithAdapt(b *testing.B) {
	v := New()
	v.Register(
		Rule{
			Name: "eq",
			Handle: AdaptHandlerFunc(func(ctx context.Context, value int64, reference int64) error {
				if value != reference {
					return fmt.Errorf("expected %d, got %d", reference, value)
				}
				return nil
			}),
		},
		Rule{
			Name: "eq2",
			Handle: AdaptHandlerFunc(func(ctx context.Context, value, reference float64) error {
				if value != reference {
					return fmt.Errorf("expected %v, got %v", reference, value)
				}
				return nil
			}),
		},
	)

	type mock struct {
		Id1 int `validate:"required;eq=1"`
		Id2 int `validate:"required;eq2=2"`
		Id3 int `validate:"eq=2"`
	}

	mod := &mock{
		Id1: 1,
		Id2: 2,
		Id3: 0,
	}

	ctx := context.Background()

	b.ReportAllocs()
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			if err := v.ValidateStruct(ctx, mod); err != nil {
				b.Fatal(err)
			}
		}
	})
}
