/*
 *  Copyright (c) 2024-2026 Mikhail Knyazhev <markus621@yandex.com>. All rights reserved.
 *  Use of this source code is governed by a BSD 3-Clause license that can be found in the LICENSE file.
 */

package validate

import (
	"context"
	"fmt"
	"reflect"
	"runtime"
)

// GenericHandlerFunc builds a HandlerFunc for a strongly typed validation
// function without reflection in the call path.
//
// It accepts the common shape:
//
//	fn(ctx context.Context, value V, opt O) error
//
// and converts `any` values from the call site into the typed parameters with
// a plain type assertion (no runtime reflection in the hot path). String
// values are decoded via StringDecode, so struct tags like
// `validate:"rule=opt"` keep working.
//
// Signed differences from AdaptHandlerFunc and generated adapters:
//   - nil value is passed to fn as the zero value (like AdaptHandlerFunc);
//     generated adapters reject nil;
//   - Exactly one option is expected. Multi-option functions should use
//     govld (generated adapters) or AdaptHandlerFunc.
//
// Example:
//
//	v.Register(validate.Rule{
//		Name:   "uid",
//		Handle: validate.GenericHandlerFunc(ValidateUID), // (ctx, value int64, min int64) error
//	})
func GenericHandlerFunc[V any, O any](fn func(ctx context.Context, value V, opt O) error) HandlerFunc {
	// Captured once at construction time: no reflection in the call path.
	name := runtime.FuncForPC(reflect.ValueOf(fn).Pointer()).Name()

	return func(ctx context.Context, value any, opts ...any) error {
		if len(opts) != 1 {
			return fmt.Errorf("%s: expected 1 option, got %d", name, len(opts))
		}

		v, err := convertTo[V](value)
		if err != nil {
			return fmt.Errorf("%s: value type mismatch error: %w", name, err)
		}

		o, err := convertTo[O](opts[0])
		if err != nil {
			return fmt.Errorf("%s: option error: %w", name, err)
		}

		return fn(ctx, v, o)
	}
}

func convertTo[T any](value any) (T, error) {
	var zero T
	if value == nil {
		return zero, nil
	}
	if s, ok := value.(string); ok {
		if err := StringDecode(&zero, s); err != nil {
			return zero, err
		}
		return zero, nil
	}
	v, ok := value.(T)
	if !ok {
		return zero, fmt.Errorf("expected %T, got %T", zero, value)
	}
	return v, nil
}
