/*
 *  Copyright (c) 2024-2026 Mikhail Knyazhev <markus621@yandex.com>. All rights reserved.
 *  Use of this source code is governed by a BSD 3-Clause license that can be found in the LICENSE file.
 */

package validate

import (
	"context"
	"fmt"
	"reflect"
	"sync"
)

var (
	ctxType = reflect.TypeFor[context.Context]()
	errType = reflect.TypeFor[error]()
)

const requireArgs = 2

func adaptError(err error) HandlerFunc {
	return func(ctx context.Context, value any, opts ...any) error {
		return err
	}
}

func AdaptHandlerFunc(fn any) HandlerFunc {
	fnVal := reflect.ValueOf(fn)
	fnType := fnVal.Type()

	if fnType.Kind() != reflect.Func {
		return adaptError(fmt.Errorf("AdaptHandlerFunc: expects a function"))
	}

	numIn := fnType.NumIn()
	if numIn < requireArgs {
		return adaptError(fmt.Errorf("AdaptHandlerFunc: function must have at least 2 arguments (ctx, value)"))
	}

	if !fnType.In(0).Implements(ctxType) {
		return adaptError(fmt.Errorf("AdaptHandlerFunc: first argument must implement context.Context"))
	}

	if fnType.NumOut() != 1 || !fnType.Out(0).Implements(errType) {
		return adaptError(fmt.Errorf("AdaptHandlerFunc: function must return exactly one value of type error"))
	}

	numOpts := numIn - requireArgs
	targetValType := fnType.In(1)
	optTypes := make([]reflect.Type, numOpts)
	for i := 0; i < numOpts; i++ {
		optTypes[i] = fnType.In(i + requireArgs)
	}
	// Precomputed once: value passed when fn is called with nil value.
	zeroVal := reflect.Zero(targetValType)
	argsPool := sync.Pool{New: func() any {
		args := make([]reflect.Value, numIn)
		return &args
	}}

	return func(ctx context.Context, value any, opts ...any) error {
		if len(opts) < numOpts {
			return fmt.Errorf("AdaptHandlerFunc: missing arguments, expected %d options, got %d", numOpts, len(opts))
		}

		argsPtr := argsPool.Get().(*[]reflect.Value)
		args := *argsPtr
		args[0] = reflect.ValueOf(ctx)

		if value == nil {
			args[1] = zeroVal
		} else {
			rVal, err := castReflect(value, targetValType)
			if err != nil {
				argsPool.Put(argsPtr)
				return fmt.Errorf("AdaptHandlerFunc: value type mismatch error: %w", err)
			}
			args[1] = rVal
		}

		for i := 0; i < numOpts; i++ {
			rVal, err := castReflect(opts[i], optTypes[i])
			if err != nil {
				argsPool.Put(argsPtr)
				return fmt.Errorf("AdaptHandlerFunc: option %d error: %w", i, err)
			}
			args[i+requireArgs] = rVal
		}

		res := fnVal.Call(args)
		argsPool.Put(argsPtr)
		if !res[0].IsNil() {
			return res[0].Interface().(error)
		}

		return nil
	}
}

//nolint:gocyclo
func castReflect(val any, target reflect.Type) (reflect.Value, error) {
	if s, ok := val.(string); ok {
		switch target.Kind() {
		case reflect.String:
			return reflect.ValueOf(s), nil

		case reflect.Int:
			var v int
			if err := StringDecode(&v, s); err != nil {
				return reflect.Value{}, err
			}
			return reflect.ValueOf(v), nil
		case reflect.Int8:
			var v int8
			if err := StringDecode(&v, s); err != nil {
				return reflect.Value{}, err
			}
			return reflect.ValueOf(v), nil
		case reflect.Int16:
			var v int16
			if err := StringDecode(&v, s); err != nil {
				return reflect.Value{}, err
			}
			return reflect.ValueOf(v), nil
		case reflect.Int32:
			var v int32
			if err := StringDecode(&v, s); err != nil {
				return reflect.Value{}, err
			}
			return reflect.ValueOf(v), nil
		case reflect.Int64:
			var v int64
			if err := StringDecode(&v, s); err != nil {
				return reflect.Value{}, err
			}
			return reflect.ValueOf(v), nil

		case reflect.Uint:
			var v uint
			if err := StringDecode(&v, s); err != nil {
				return reflect.Value{}, err
			}
			return reflect.ValueOf(v), nil
		case reflect.Uint8:
			var v uint8
			if err := StringDecode(&v, s); err != nil {
				return reflect.Value{}, err
			}
			return reflect.ValueOf(v), nil
		case reflect.Uint16:
			var v uint16
			if err := StringDecode(&v, s); err != nil {
				return reflect.Value{}, err
			}
			return reflect.ValueOf(v), nil
		case reflect.Uint32:
			var v uint32
			if err := StringDecode(&v, s); err != nil {
				return reflect.Value{}, err
			}
			return reflect.ValueOf(v), nil
		case reflect.Uint64:
			var v uint64
			if err := StringDecode(&v, s); err != nil {
				return reflect.Value{}, err
			}
			return reflect.ValueOf(v), nil

		case reflect.Float32:
			var v float32
			if err := StringDecode(&v, s); err != nil {
				return reflect.Value{}, err
			}
			return reflect.ValueOf(v), nil
		case reflect.Float64:
			var v float64
			if err := StringDecode(&v, s); err != nil {
				return reflect.Value{}, err
			}
			return reflect.ValueOf(v), nil

		case reflect.Bool:
			var v bool
			if err := StringDecode(&v, s); err != nil {
				return reflect.Value{}, err
			}
			return reflect.ValueOf(v), nil

		default:
			// fall through to generic reflection path below
		}
	}

	v := reflect.ValueOf(val)
	if v.Type() == target {
		return v, nil
	}

	if v.Type().ConvertibleTo(target) {
		return v.Convert(target), nil
	}

	return reflect.Value{}, fmt.Errorf("cannot convert %T to %v", val, target)
}
