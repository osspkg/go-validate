/*
 *  Copyright (c) 2024-2026 Mikhail Knyazhev <markus621@yandex.com>. All rights reserved.
 *  Use of this source code is governed by a BSD 3-Clause license that can be found in the LICENSE file.
 */

package main

import (
	"context"
	"fmt"

	"go.osspkg.com/validate"
)

type User struct {
	Age int `validate:"required;gt=18"`
}

func greaterThan(_ context.Context, value, min int) error {
	if value <= min {
		return fmt.Errorf("must be greater than %d", min)
	}
	return nil
}

func main() {
	v := validate.New()
	if err := v.Register(validate.Rule{
		Name:   "gt",
		Handle: validate.AdaptHandlerFunc(greaterThan),
	}); err != nil {
		panic(err)
	}

	if err := v.ValidateStruct(context.Background(), User{Age: 20}); err != nil {
		panic(err)
	}

	fmt.Println("valid")
}
