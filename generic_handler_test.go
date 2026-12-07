/*
 *  Copyright (c) 2024-2026 Mikhail Knyazhev <markus621@yandex.com>. All rights reserved.
 *  Use of this source code is governed by a BSD 3-Clause license that can be found in the LICENSE file.
 */

package validate

import (
	"context"
	"errors"
	"testing"
)

func TestGenericHandlerFunc(t *testing.T) {
	wantErr := errors.New("rejected")
	h := GenericHandlerFunc(func(_ context.Context, value int, min int) error {
		if value <= min {
			return wantErr
		}
		return nil
	})

	for _, tc := range []struct {
		name  string
		value any
		opts  []any
		want  error
	}{
		{name: "typed values", value: 5, opts: []any{3}},
		{name: "string values", value: "5", opts: []any{"3"}},
		{name: "nil becomes zero", value: nil, opts: []any{1}, want: wantErr},
		{name: "wrong value type", value: "bad", opts: []any{1}, want: errors.New("conversion")},
		{name: "wrong option type", value: 5, opts: []any{true}, want: errors.New("conversion")},
		{name: "wrong option count", value: 5, opts: nil, want: errors.New("count")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := h(context.Background(), tc.value, tc.opts...)
			if tc.want == nil && err != nil {
				t.Fatalf("handler error = %v", err)
			}
			if tc.want == wantErr && !errors.Is(err, wantErr) {
				t.Fatalf("handler error = %v, want wrapped rejection", err)
			}
			if tc.want != nil && tc.want != wantErr && err == nil {
				t.Fatal("handler error = nil, want conversion/count error")
			}
		})
	}
}
